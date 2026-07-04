package common

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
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

func ConvertNumberToAlphabetThingy(num int) string {
	nums := strconv.Itoa(num);
	runearr := make([]rune, 0);
	for _, d := range nums {
		runearr = append(runearr, d + 17)
	}
	return string(runearr);
}

func RandIntString(len int) string {
	intslice := rand.Perm(len);
	strb := strings.Builder{};
	for _, d := range intslice {
		strb.WriteString(strconv.Itoa(d));
	}
	return strb.String();
}

func UnmarshalJSON(path string, object any) {
	f, err := os.Open(path);
	if err != nil {
		log.Fatalf("error while opening world.json: %v", err);
	}
	data, err := io.ReadAll(f);
	if err != nil {
		log.Fatalf("error reading world.json: %v", err);
	}
	err = json.Unmarshal(data, &object);
	if err != nil {
		log.Fatalf("error unmarshaling world.json: %v", err);
	}
}

func AuthParseName(auth string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(auth);
	if err != nil {
		return "", err;
	}
	return strings.Split(string(decoded), ":")[0], nil
}
