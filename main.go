package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

//Problem : fatalf closes connection when the id for get request doesnt exist

var db *pgx.Conn

type Album struct {
	Id     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

func PrintError(message string, err error) {
	if err != nil {
		log.Fatalf("%s: %v", message, err)
	}
}

func Connect() *pgx.Conn {
	connStr := "postgres://postgres:password@localhost:5432/recordings"
	db, err := pgx.Connect(context.Background(), connStr)
	PrintError("error connecting to database", err)
	return db
}

func GetAlbums(c *gin.Context) {
	var albums []Album
	rows, err := db.Query(context.Background(), `select * from album`)
	PrintError("error retreiving rows:", err)

	for rows.Next() {
		var album Album
		err := rows.Scan(&album.Id, &album.Title, &album.Artist, &album.Price)
		PrintError("error scanning rows:", err)
		albums = append(albums, album)
	}

	if err = rows.Err(); err != nil {
		PrintError("error collecting rows during scanning:", err)
	}

	c.IndentedJSON(http.StatusOK, albums)
}

func GetAlbumById(c *gin.Context) {
	id := c.Param("id")
	var album Album
	row := db.QueryRow(context.Background(), `select title, artist, price from album where id = $1`, id)
	err := row.Scan(&album.Title, &album.Artist, &album.Price)
	PrintError("error scanning entry from the database:", err)

	c.IndentedJSON(http.StatusFound, album)
}

func UpdateAlbum(c *gin.Context) {
	var newAlbum Album
	if err := c.BindJSON(&newAlbum); err != nil {
		PrintError("error binding json:", err)
	}

	result, err := db.Exec(context.Background(), `update album set title = $1, artist = $2, price = $3 where id = $4`, newAlbum.Title, newAlbum.Artist, newAlbum.Price, &newAlbum.Id)
	PrintError("error updating database entry:", err)

	if result.Update() {
		c.IndentedJSON(http.StatusOK, newAlbum)
	}
}

func AddAlbum(c *gin.Context) {
	var newAlbum Album
	if err := c.BindJSON(&newAlbum); err != nil {
		PrintError("error binding json: ", err)
	}
	result, err := db.Exec(context.Background(), `insert into album(title, artist, price) values($1, $2, $3) `, newAlbum.Title, newAlbum.Artist, newAlbum.Price)
	PrintError("error inserting entry to database", err)

	if result.Insert() {
		c.IndentedJSON(http.StatusCreated, newAlbum)
	}
}

func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	result, err := db.Exec(context.Background(), `delete from album where id = $1`, id)
	PrintError("error deleting an entry from database:", err)
	if result.Delete() {
		c.IndentedJSON(http.StatusGone, nil)
	}
}

func main() {
	db = Connect()

	router := gin.Default()
	router.GET("/albums", GetAlbums)
	router.GET("/albums/:id", GetAlbumById)
	router.PUT("/albums", UpdateAlbum)
	router.POST("/albums", AddAlbum)
	router.DELETE("/albums/:id", DeleteAlbum)

	router.Run("localhost:8080")
}
