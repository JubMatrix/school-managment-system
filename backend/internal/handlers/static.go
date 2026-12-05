package handlers

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// ServeFrontend serves the built React app from dir. Unknown paths get index.html so
// React Router can handle them; unknown /api paths still get a JSON 404.
func ServeFrontend(router *gin.Engine, dir string) {
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		log.Printf("Frontend build not found in %s, serving the API only", dir)
		return
	}
	log.Printf("Serving frontend from %s", dir)

	files := http.Dir(dir)
	fileServer := http.FileServer(files)
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") {
			utils.Error(c, http.StatusNotFound, "route not found")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			utils.Error(c, http.StatusNotFound, "route not found")
			return
		}
		if f, err := files.Open(path); err == nil {
			stat, statErr := f.Stat()
			_ = f.Close()
			if statErr == nil && !stat.IsDir() {
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		c.File(index)
	})
}
