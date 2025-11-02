package repository

import (
	"database/sql"
	"fmt"
	"mini-project-buku/structs"
)

func GetAllBuku(db *sql.DB) (result []structs.Buku, err error) {
	sql := "SELECT * FROM buku"

	rows, err := db.Query(sql)
	if err != nil {
		return
	}

	defer rows.Close()
	for rows.Next() {
		var buku structs.Buku

		err = rows.Scan(&buku.ID, &buku.Judul, &buku.Pengarang, &buku.TahunTerbit, &buku.IDKategori)
		if err != nil {
			return
		}

		result = append(result, buku)
	}

	return
}

func GetBuku(db *sql.DB, buku structs.Buku) (result structs.Buku, err error) {
	sql := "SELECT id, judul, pengarang, tahun_terbit, id_kategori FROM buku WHERE id = $1"

	rows, err := db.Query(sql, buku.ID)
	if err != nil {
		return
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&buku.ID, &buku.Judul, &buku.Pengarang, &buku.TahunTerbit, &buku.IDKategori)
		if err != nil {
			return
		}
	} else {
		return result, fmt.Errorf("buku dengan ID %d tidak ditemukan", buku.ID)
	}

	return buku, nil
}

func InsertBuku(db *sql.DB, buku *structs.Buku) (err error) {
	sql := "INSERT INTO buku(judul, pengarang, tahun_terbit, id_kategori) VALUES ($1, $2, $3, $4) RETURNING id"

	errs := db.QueryRow(sql, buku.Judul, buku.Pengarang, buku.TahunTerbit, buku.IDKategori).Scan(&buku.ID)

	return errs
}

func UpdateBuku(db *sql.DB, buku structs.Buku) (err error) {
	sql := "UPDATE buku SET judul = $1, pengarang = $2, tahun_terbit = $3, id_kategori = $4 WHERE id = $5"

	errs := db.QueryRow(sql, buku.Judul, buku.Pengarang, buku.TahunTerbit, buku.IDKategori, buku.ID)

	return errs.Err()
}

func DeleteBuku(db *sql.DB, buku structs.Buku) (err error) {
	sql := "DELETE FROM buku WHERE id = $1"

	errs := db.QueryRow(sql, buku.ID)
	return errs.Err()
}
