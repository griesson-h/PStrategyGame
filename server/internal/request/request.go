package request

import (
	"errors"
	"io"
	"psg-backend/internal/headers"
	"strconv"
	"strings"
	"unicode"
)

type ParserState int;
const (
	PARSER_STATE_INITIALIZING = iota;
	PARSER_STATE_HEADERS;
	PARSER_STATE_BODY;
	PARSER_STATE_DONE;
)

type RequestLine struct {
	HTTPVersion string;
	RequestTarget string;
	Method string;
}

type Request struct {
	RequestLine RequestLine;
	Headers headers.Headers;
	Body []byte;
	state ParserState;
}

func (r *Request) done() bool {
	return r.state == PARSER_STATE_DONE;
}

var (
	ILL_FORMED_REQUEST_LINE = errors.New("ill-formed request-line");
	NOT_SUPPORTED_HTTP_VERSION = errors.New("http versions aside of 1.1 are not supported");
	BODY_IS_BIGGER_THAN_PROVIDED = errors.New("body is bigger than provided header 'Content-Length'");
)

func (r *Request) parse(b []byte) (int32, error) {
	read := int32(0);

out:
	for {
		switch r.state {
			case PARSER_STATE_INITIALIZING:
				rl, n, err := parseRequestLine(b[read:]);
				if err != nil {
					return read, err;
				}
				if n == 0 {
					break out;
				}
				read += int32(n);
				if rl != nil {
					r.RequestLine = *rl;
					r.state = PARSER_STATE_HEADERS;
				}
			case PARSER_STATE_HEADERS:
				n, done, err := r.Headers.Parse(b[read:])
				read += int32(n);
				if done {
					if r.Headers.Get("Content-Length") != "" {
						_, err := strconv.Atoi(r.Headers.Get("Content-Length"));
						if err != nil {
							return read, errors.New("header 'Content-Length' should be an integer");
						}
						r.state = PARSER_STATE_BODY;
					} else {
						r.state = PARSER_STATE_DONE;
					}
				}
				if err != nil {
					return read, err;
				}
				if n == 0 {
					break out;
				}
			case PARSER_STATE_BODY:
				i, _ := strconv.Atoi(r.Headers.Get("Content-Length"))
				if len(b[read:]) == i {
					r.Body = b[read:];
					r.state = PARSER_STATE_DONE
				} else if len(b[read:]) > i {
					return read, BODY_IS_BIGGER_THAN_PROVIDED;
				} else {
					break out;
				}
			case PARSER_STATE_DONE:
				break out;
		}
	}
	return int32(read), nil;
}

func parseRequestLine(l []byte) (*RequestLine, int, error) {
	endl := strings.Index(string(l), "\r\n");
	if endl == -1 {
		return nil, 0, nil;
	}

	linestr := string(l[:endl]);
	read := endl + len("\r\n");
	
	components := strings.Split(strings.Trim(linestr, " "), " ");
	if len(components) != 3 {
		return nil, read, ILL_FORMED_REQUEST_LINE;
	}

	currentComponent := 0;
	for _, c := range components[currentComponent] {
		if !unicode.IsUpper(c) {
			return nil, read, ILL_FORMED_REQUEST_LINE;
		}
	}
	method := strings.Trim(components[currentComponent], " ");

	requestTarget := "";
	currentComponent++;
	requestTarget = strings.Trim(components[currentComponent], " ");

	currentComponent++;

	httpv := components[currentComponent];

	httpvs := strings.Split(strings.Trim(httpv, " "), "/");

	if httpvs[1] != "1.1" || httpvs[0] != "HTTP" {
		return nil, read, NOT_SUPPORTED_HTTP_VERSION;
	}

	return &RequestLine{httpvs[1], requestTarget, method}, read, nil;
}

var (
	REQUEST_LINE_DOES_NOT_EXIST = errors.New("request line does not exit");
)

func RequestFromReader(reader io.Reader) (*Request, error) {
	buffer := make([]byte, 1028);
	haveRead := int32(0);

	request := &Request {
		Headers: headers.Headers{},
		state: PARSER_STATE_INITIALIZING,
	};
	
	for !request.done() {
		n, err := reader.Read(buffer[haveRead:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				if !request.done() {
					return nil, errors.New("ill-formed request or connection loss")
				}
				return nil, nil;
			}
			return nil, err;
		}
		haveRead += int32(n);

		parsedOut, err := request.parse(buffer[:haveRead])
		if err != nil {
			return nil, err;
		}
		copy(buffer, buffer[parsedOut:haveRead]);
		haveRead -= parsedOut;
	}

	return request, nil;
}
