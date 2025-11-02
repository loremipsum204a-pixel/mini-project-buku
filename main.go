package main

import (
	// "mini-project-buku/controllers"
	"mini-project-buku/database"
	"mini-project-buku/routes"
	// "github.com/gin-gonic/gin"
)

func main() {
	database.Initiator()

	// router := gin.Default()
	// router.GET("/buku", controllers.GetAllBuku)
	// router.GET("/buku/:id", controllers.GetBuku)
	// router.POST("/buku", controllers.InsertBuku)
	// router.PUT("/buku/:id", controllers.UpdateBuku)
	// router.DELETE("/buku/:id", controllers.DeleteBuku)

	// router.GET("/kategori", controllers.GetAllKategori)
	// router.GET("/kategori/:id", controllers.GetKategori)
	// router.POST("/kategori", controllers.InsertKategori)
	// router.PUT("/kategori/:id", controllers.UpdateKategori)
	// router.DELETE("/kategori/:id", controllers.DeleteKategori)

	router := routes.SetupRouter()
	router.Run(":8080")
}
