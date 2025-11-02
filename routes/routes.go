package routes

import (
	"mini-project-buku/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	buku := router.Group("/buku")
	{
		buku.GET("/", controllers.GetAllBuku)
		buku.GET("/:id", controllers.GetBuku)
		buku.POST("/", controllers.InsertBuku)
		buku.PUT("/:id", controllers.UpdateBuku)
		buku.DELETE("/:id", controllers.DeleteBuku)
	}

	kategori := router.Group("/kategori")
	{
		kategori.GET("/", controllers.GetAllKategori)
		kategori.GET("/:id", controllers.GetKategori)
		kategori.POST("/", controllers.InsertKategori)
		kategori.PUT("/:id", controllers.UpdateKategori)
		kategori.DELETE("/:id", controllers.DeleteKategori)
	}

	return router
}
