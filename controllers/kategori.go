package controllers

import (
	"mini-project-buku/database"
	"mini-project-buku/repository"
	"mini-project-buku/structs"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAllKategori(c *gin.Context) {
	var (
		result gin.H
	)

	kategori, err := repository.GetAllKategori(database.DbConnection)

	if err != nil {
		result = gin.H{
			"result": err.Error(),
		}
	} else {
		result = gin.H{
			"result": kategori,
		}
	}

	c.JSON(http.StatusOK, result)
}

func GetKategori(c *gin.Context) {
	var kategori structs.Kategori
	id, _ := strconv.Atoi(c.Param("id"))

	var (
		result gin.H
	)

	kategori.ID = id
	kategori, err := repository.GetKategori(database.DbConnection, kategori)

	if err != nil {
		result = gin.H{
			"result": err.Error(),
		}
	} else {
		result = gin.H{
			"result": kategori,
		}
	}

	c.JSON(http.StatusOK, result)
}

func InsertKategori(c *gin.Context) {
	var kategori structs.Kategori

	err := c.BindJSON(&kategori)
	if err != nil {
		panic(err)
	}

	err = repository.InsertKategori(database.DbConnection, &kategori)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, kategori)
}

func UpdateKategori(c *gin.Context) {
	var kategori structs.Kategori
	id, _ := strconv.Atoi(c.Param("id"))

	err := c.BindJSON(&kategori)
	if err != nil {
		panic(err)
	}

	kategori.ID = id

	err = repository.UpdateKategori(database.DbConnection, kategori)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, kategori)
}

func DeleteKategori(c *gin.Context) {
	var kategori structs.Kategori
	id, _ := strconv.Atoi(c.Param("id"))

	kategori.ID = id
	err := repository.DeleteKategori(database.DbConnection, kategori)
	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, kategori)
}
