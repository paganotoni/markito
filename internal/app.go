package internal

import (
	"cmp"
	"os"

	"markito/internal/documents"
	"markito/internal/markdown"
	"markito/internal/system/assets"

	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/server"
	"go.leapkit.dev/core/server/session"
)

// DB is the database connection builder function
// that will be used by the application based on the driver and
// connection string.
var DB = db.ConnectionFn(
	cmp.Or(os.Getenv("DATABASE_URL"), "markito.db"),
	db.WithDriver("sqlite3"),
)

func New() (*server.Server, error) {
	r := server.New(
		server.WithHost(cmp.Or(os.Getenv("HOST"), "0.0.0.0")),
		server.WithPort(cmp.Or(os.Getenv("PORT"), "3000")),

		server.WithSession(
			cmp.Or(os.Getenv("SESSION_SECRET"), "d720c059-9664-4980-8169-1158e167ae57"),
			cmp.Or(os.Getenv("SESSION_NAME"), "markito_session"),
			session.WithSecure(os.Getenv("GO_ENV") == "production"),
		),
	)

	// Services that will be injected in the context
	r.Use(server.InCtxMiddleware("documentsService", documents.NewService(DB)))

	r.HandleFunc("GET /api/documents/{id}", documents.APIGet)
	r.HandleFunc("POST /api/documents", documents.APICreate)
	r.HandleFunc("PUT /api/documents/{id}", documents.APIUpdate)

	r.HandleFunc("GET /{$}", documents.New)
	r.HandleFunc("GET /health", check(DB))
	r.HandleFunc("POST /parse", markdown.Parse)
	r.HandleFunc("POST /save", documents.Save)
	r.HandleFunc("GET /raw/{id}/md", documents.Markdown)
	r.HandleFunc("GET /raw/{id}/html", documents.RenderHTML)
	r.HandleFunc("GET /{id}", documents.Open)
	r.HandleFunc("GET /list/all", documents.All)
	r.HandleFunc("DELETE /list/all/{id}", documents.Delete)

	r.Folder(assets.Manager.HandlerPattern(), assets.Manager)
	return r, nil
}
