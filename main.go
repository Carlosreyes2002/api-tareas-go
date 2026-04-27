package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"

    _ "github.com/lib/pq"
)

var db *sql.DB

type Tarea struct {
    ID     int    `json:"id"`
    Titulo string `json:"titulo"`
}

func main() {
    // Conexión a la base de datos
    // Nota: "db" es el nombre del servicio en docker-compose
    connStr := fmt.Sprintf(
        "host=%s port=5432 user=usuario password=secreto dbname=tareas sslmode=disable",
        os.Getenv("DB_HOST"),
    )

    var err error
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }

    // Crear tabla si no existe
    db.Exec(`CREATE TABLE IF NOT EXISTS tareas (
        id SERIAL PRIMARY KEY,
        titulo TEXT NOT NULL
    )`)

    http.HandleFunc("/tareas", manejarTareas)
    log.Println("Servidor corriendo en :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

func manejarTareas(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    if r.Method == "GET" {
        rows, _ := db.Query("SELECT id, titulo FROM tareas")
        defer rows.Close()

        tareas := []Tarea{}  // slice vacío en vez de nil
        for rows.Next() {
            var t Tarea
            rows.Scan(&t.ID, &t.Titulo)
            tareas = append(tareas, t)
        }
        json.NewEncoder(w).Encode(tareas)

    } else if r.Method == "POST" {
        var t Tarea
        json.NewDecoder(r.Body).Decode(&t)
        db.QueryRow(
            "INSERT INTO tareas(titulo) VALUES($1) RETURNING id", t.Titulo,
        ).Scan(&t.ID)
        json.NewEncoder(w).Encode(t)

        } else if r.Method == "DELETE" {
            var t Tarea
            json.NewDecoder(r.Body).Decode(&t)
            db.Exec("DELETE FROM tareas WHERE id = $1", t.ID)
            w.WriteHeader(http.StatusNoContent)
        
    }
}