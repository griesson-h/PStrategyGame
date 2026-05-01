package common

import (
	"io"
	"log"
	"os"
	"strconv"
)

func WriteBuf(w io.Writer, b []byte) {
	_, err := w.Write(b);
	if err != nil {
		log.Printf("error writing into buffer/connection: %v", err)
	}
}

func FileExists(f string) bool {
	if _, err := os.Stat(f); os.IsNotExist(err) {
		return false;
	}
	return true;
}

func StoI(str string) int {
	i, err := strconv.Atoi(str);
	if err != nil {
		log.Printf("error parsing to int: %v", err);
		return -1;
	}
	return i;
}
