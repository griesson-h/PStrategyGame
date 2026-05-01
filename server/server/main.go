package main

import (
	"log"
	"os"
	"os/signal"
	"psg-backend/internal/server"
	"syscall"
)

const port = 6969
const worldf = "./world";
var world = World{};

//func handler(w *response.Writer, req *request.Request) {
//	h := w.DefaultHeaders();
//	h.Replace("Content-Type", "text/plain");
//	h.Replace("Access-Control-Allow-Origin", "*")
//	w.WriteStatusLine(response.StatusSuccess);
//	w.AssignHeaders(h);
//	w.WriteHeaders();
//	w.WriteBody([]byte(
//`Hello from localhost:6969!`,
//	))
//}


func main() {
	initChecks(os.Args);

	server, err := server.Serve(port, handler);
	log.Println("Server started on port", port)
	defer func(){
		err := server.Close()
		if err != nil {
			log.Printf("%v",err);
		}
	}()
	if err != nil {
		log.Fatal(err);
	}
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	ExitChecks();
	log.Println("Server gracefully stopped");
}
