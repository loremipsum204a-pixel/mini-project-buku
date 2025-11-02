package repository

import (
	"database/sql"
	"fmt"
	"mini-project-buku/structs"
)

func GetAllKategori(db *sql.DB) (result []structs.Kategori, err error) {
	sql := "SELECT id, nama FROM kategori"

	rows, err := db.Query(sql)
	if err != nil {
		return
	}

	defer rows.Close()
	for rows.Next() {
		var kategori structs.Kategori

		err = rows.Scan(&kategori.ID, &kategori.Nama)
		if err != nil {
			return
		}

		result = append(result, kategori)
	}

	return
}

func GetKategori(db *sql.DB, kategori structs.Kategori) (result structs.Kategori, err error) {
	sql := "SELECT id, nama  FROM kategori WHERE id = $1"

	rows, err := db.Query(sql, kategori.ID)
	if err != nil {
		return
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&kategori.ID, &kategori.Nama)
		if err != nil {
			return
		}
	} else {
		return result, fmt.Errorf("kategori dengan ID %d tidak ditemukan", kategori.ID)
	}

	return kategori, nil
}

func InsertKategori(db *sql.DB, kategori *structs.Kategori) (err error) {
	sql := "INSERT INTO kategori(nama) VALUES ($1) RETURNING id"

	errs := db.QueryRow(sql, kategori.Nama).Scan(&kategori.ID)

	return errs
}

func UpdateKategori(db *sql.DB, kategori structs.Kategori) (err error) {
	sql := "UPDATE kategori SET nama = $1 WHERE id = $2"

	errs := db.QueryRow(sql, kategori.Nama, kategori.ID)

	return errs.Err()
}

func DeleteKategori(db *sql.DB, kategori structs.Kategori) (err error) {
	sql := "DELETE FROM kategori WHERE id = $1"

	errs := db.QueryRow(sql, kategori.ID)
	return errs.Err()
}
