package structs

type Kategori struct {
	ID   int    `json:"id"`
	Nama string `json:"nama" binding:"required"`
}
