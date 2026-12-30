package main 

import ( "fmt"
         "log"
         "mig-databases/internal/migrar" 
)

func main () {
        fmt.Print("iniciando processo convesão do DB")

        err := migrar.RunMigration()
        if err != nil {
                log.Fatalf("erro durante o processo %v", err)
        }
         fmt.Println("coversão concluida")
        
}
        
