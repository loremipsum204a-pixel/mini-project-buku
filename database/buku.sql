CREATE TABLE kategori (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(100)
);

CREATE TABLE buku (
    id SERIAL PRIMARY KEY,
    judul VARCHAR(200),
    pengarang VARCHAR(100),
    tahun_terbit INT,
    id_kategori INT
);
