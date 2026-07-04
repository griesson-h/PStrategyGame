package main

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
	"text/tabwriter"
)

func CmdLoop() {
	reader := bufio.NewReader(os.Stdin)
	for {
		if StopCmd.Load() {continue;}
		fmt.Print("> ");
		inputln, _ := reader.ReadString('\n');
		switch (inputln) {
		case "duck\n":
			fmt.Println("duck duck");
		case "shutdown\n":
			ExitChan <- syscall.SIGTERM;
			StopCmd.Store(true);
		case "help\n":
			fmt.Println("shutdown - shuts down");
			fmt.Println("duck - duck duck");
			fmt.Println("users - display all the registered users");
		case "users\n":
			w := tabwriter.NewWriter(os.Stdout, 0, 8, 1, '\t', tabwriter.AlignRight);
			_, _ = fmt.Fprintln(w, "auth\tID\tname\t");
			_, _ = fmt.Fprintln(w, "--\t--\t--\t");
			for _, user := range Players {
				_, _ = fmt.Fprintf(w, "%v\t%v\t%v\t\n", user.Auth, user.ID, user.Name);
			}
			_ = w.Flush();
		
		case "start\n":
			initServerStateGaming();

		default:
			fmt.Println("huh?");
		}
		if StopCmd.Load() {continue;}
	}
}
