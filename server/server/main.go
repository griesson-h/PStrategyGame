package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"psg-backend/internal/server"
	"sync/atomic"
	"syscall"
)

var StopCmd = atomic.Bool{};
const port = 6969
const worldf = "./world";
var world = World{};
var ExitChan = make(chan os.Signal, 1);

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
	StopCmd.Store(false);

	server, err := server.Serve(port, handler);
	log.Println("Server started on port", port);
	fmt.Println("To shut down the server, use [shutdown],");
	fmt.Println("To display all available commands, use [help]");
	defer func(){
		err := server.Close()
		if err != nil {
			log.Printf("%v",err);
		}
	}()
	if err != nil {
		log.Fatal(err);
	}
	go CmdLoop();
	signal.Ignore(syscall.SIGINT, syscall.SIGTERM);
	for {
		<-ExitChan;
			fmt.Printf("Are you sure you want to shut down the server? (n/Y)");
			input := string("");
			_, _ = fmt.Scanln(&input);
			if input == "Y" {
				break;
			}
			StopCmd.Store(false);
	}
	ExitChecks();
	log.Println("Server gracefully stopped");
}
