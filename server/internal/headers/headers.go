package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(map[string]string);
}

var (
	ILL_FORMED_HEADER = errors.New("ill-formed header");
)

func isValidToken(str string) bool {
	for _, c := range str {
		valid := false;
		if c >= 'a' && c <= 'z' ||
			 c >= 'A' && c <= 'Z' ||
			 c >= '0' && c <= '9' {
			valid = true;
		}
		switch c {
			case '!', '#', '$', '%', '&', '\'' , '*', '+', '-', '.', '^', '_', '`', '|', '~':
				valid = true;
		}
		if !valid {
			return false;
		}
	}
	return true;
}

func (h *Headers) Has(what string) bool {
	_, has := (*h)[strings.ToLower(what)];
	return has;
}

func (h *Headers) Get(what string) string {
	return (*h)[strings.ToLower(what)];
}

func (h *Headers) Print() {
	for head, val := range *h {
		fmt.Printf("%v: %v\r\n", head, val);
	}
}

func (h *Headers) Replace(what string, value string) {
	(*h)[strings.ToLower(what)] = value;
}

func (h *Headers) Set(what string, value string) {
	if (*h).Get(strings.ToLower(what)) != "" {
		(*h)[strings.ToLower(what)] = (*h).Get(strings.ToLower(what)) + "," + value;
	} else {
		(*h)[strings.ToLower(what)] = value;
	}
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	//fmt.Println(string(data));
	read := 0;
	endl := strings.Index(string(data), "\r\n");
	if endl == -1 {
		return 0, false, nil;
	}
	if bytes.HasPrefix(data, []byte("\r\n")) {
		return len("\r\n"), true, nil;
	}

	linestr := string(data[:endl]);
	read = endl + len("\r\n");

	components := strings.SplitN(strings.Trim(linestr, " "), ":", 2);
	if len(components) != 2 {
		return 0, false, ILL_FORMED_HEADER;
	}

	if strings.HasSuffix(components[0], " ") || !isValidToken(components[0]) {
		return 0, false, ILL_FORMED_HEADER;
	}
	h.Set(components[0], strings.Trim(components[1]," "));
	return read, false, nil;
}

