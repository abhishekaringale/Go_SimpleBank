package api

import (
	db "github.com/abhishekaringale/simplebank/db/sqlc"
	"github.com/gin-gonic/gin"
)

// Server serves HTTP requests for our banking service.
type Server struct {
	// Currently concrete *db.Store (Video 12 converts this to a Store interface so unit tests can mock the DB).
	store  *db.Store
	router *gin.Engine // unexported so external packages cannot alter routes after startup
}

// NewServer creates a new HTTP server and sets up routing.
func NewServer(store *db.Store) *Server {
	server := &Server{store: store}
	// gin.Default() attaches Logger + Recovery (panic-catching) middleware automatically (unlike gin.New()).
	router := gin.Default()

	// Route methods accept multiple HandlerFuncs: earlier ones act as middleware, the last one handles the request.
	router.POST("/accounts", server.createAccount)
	router.GET("/accounts/:id", server.getAccount)
	router.GET("/accounts", server.listAccount)

	server.router = router
	return server
}

// Start runs the HTTP server on a specific address.
// Kept public so main.go can start the server while keeping router unexported (and ready for graceful shutdown later).
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

// gin.H is a shorthand for map[string]any used to serialize quick JSON objects.
func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
