package controllers

import (
	"mini-project-buku/database"
	"mini-project-buku/repository"
	"mini-project-buku/structs"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllBuku(c *gin.Context) {
	var (
		result gin.H
	)

	buku, err := repository.GetAllBuku(database.DbConnection)

	if err != nil {
		result = gin.H{
			"result": err.Error(),
		}
	} else {
		result = gin.H{
			"result": buku,
		}
	}

	c.JSON(http.StatusOK, result)
}

func GetBuku(c *gin.Context) {
	var buku structs.Buku
	id, _ := strconv.Atoi(c.Param("id"))

	var (
		result gin.H
	)

	buku.ID = id
	buku, err := repository.GetBuku(database.DbConnection, buku)

	if err != nil {
		result = gin.H{
			"result": err.Error(),
		}
	} else {
		result = gin.H{
			"result": buku,
		}
	}

	c.JSON(http.StatusOK, result)
}

func InsertBuku(c *gin.Context) {
	var buku structs.Buku

	err := c.BindJSON(&buku)
	if err != nil {
		panic(err)
	}

	err = repository.InsertBuku(database.DbConnection, &buku)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, buku)
}

func UpdateBuku(c *gin.Context) {
	var buku structs.Buku
	id, _ := strconv.Atoi(c.Param("id"))

	err := c.BindJSON(&buku)
	if err != nil {
		panic(err)
	}

	buku.ID = id

	err = repository.UpdateBuku(database.DbConnection, buku)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, buku)
}

func DeleteBuku(c *gin.Context) {
	var buku structs.Buku
	id, _ := strconv.Atoi(c.Param("id"))

	buku.ID = id
	err := repository.DeleteBuku(database.DbConnection, buku)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, buku)
}
