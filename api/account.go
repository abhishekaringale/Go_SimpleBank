package api

import (
	"database/sql"
	"errors"
	"net/http"

	db "github.com/abhishekaringale/simplebank/db/sqlc"
	"github.com/gin-gonic/gin"
)

// Request structs use Gin + go-playground/validator struct tags:
//   json: reads JSON request body; binding:"required,oneof=USD EUR" validates inputs during ShouldBindJSON.
type createAccountRequest struct {
	Owner    string `json:"owner" binding:"required"`
	Currency string `json:"currency" binding:"required,oneof=USD EUR"`
}

func (server *Server) createAccount(ctx *gin.Context) {
	var req createAccountRequest
	// Pass &req (pointer) so Gin can populate fields (Go is pass-by-value).
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	arg := db.CreateAccountParams{
		Owner:    req.Owner,
		Currency: req.Currency,
		Balance:  0, // Always initialize balance to 0 server-side; never trust client-supplied balance.
	}

	// *gin.Context implements Go's context.Context interface, propagating client disconnects/timeouts to Postgres.
	account, err := server.store.CreateAccount(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, account)
}

// uri:"id" binds the :id path segment (/accounts/:id) when calling ShouldBindUri.
type getAccountRequest struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

func (server *Server) getAccount(ctx *gin.Context) {
	var req getAccountRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	account, err := server.store.GetAccount(ctx, req.ID)
	if err != nil {
		// errors.Is safely matches wrapped sql.ErrNoRows errors (preferred over == in modern Go).
		if errors.Is(err, sql.ErrNoRows) {
			ctx.JSON(http.StatusNotFound, errorResponse(err))
			return
		}

		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, account)
}

// form:"..." binds URL query parameters (?page_id=1&page_size=5) via ShouldBindQuery.
// Note: validator's `required` treats Go zero values (0, "", false) as missing—use pointers (*int32) if 0 must be allowed.
type listAccountRequest struct {
	PageID   int32 `form:"page_id" binding:"required,min=1"`
	PageSize int32 `form:"page_size" binding:"required,min=5,max=10"`
}

func (server *Server) listAccount(ctx *gin.Context) {
	var req listAccountRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	arg := db.ListAccountsParams{
		Limit:  req.PageSize,
		Offset: (req.PageID - 1) * req.PageSize, // 1-indexed page_id -> SQL 0-indexed row offset
	}

	accounts, err := server.store.ListAccounts(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, accounts)
}
