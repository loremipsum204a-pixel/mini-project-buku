package structs

type Buku struct {
	ID          int    `json:"id"`
	Judul       string `json:"judul" binding:"required"`
	Pengarang   string `json:"pengarang" binding:"required"`
	TahunTerbit int    `json:"tahun_terbit" binding:"required"`
	IDKategori  int    `json:"id_kategori" binding:"required"`
}
