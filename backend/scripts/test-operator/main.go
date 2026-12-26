// Command test-operator gives a conformance test the operator API that it
// needs to create tokens, in the form of reference-csms. The API of the CSMS
// has another form and needs a sign-in, so this program runs the command
// evcore-csms for each request. It is only for the package test, so it
// is not in the package.
//
//	PUT /tokens/{id} {"status":"Accepted|Blocked","groupId":"FLEET"}
//
// usage: test-operator [-listen address]
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os/exec"
	"time"
)

const readTimeout = 5 * time.Second

// entry is the token of a request.
type entry struct {
	Status  string `json:"status"`
	GroupID string `json:"groupId"`
}

func main() {
	address := flag.String("listen", "127.0.0.1:8101", "the listen address")

	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /tokens/{id}", setToken)

	server := new(http.Server)
	server.Addr = *address
	server.Handler = mux
	server.ReadHeaderTimeout = readTimeout

	log.Fatal(server.ListenAndServe())
}

// setToken stores the token of the request.
func setToken(writer http.ResponseWriter, request *http.Request) {
	var tok entry

	err := json.NewDecoder(request.Body).Decode(&tok)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)

		return
	}

	args := []string{"token", "set"}

	switch tok.Status {
	case "Accepted":
	case "Blocked":
		args = append(args, "-blocked")
	default:
		http.Error(writer, "no command for "+tok.Status, http.StatusBadRequest)

		return
	}

	if tok.GroupID != "" {
		args = append(args, "-group", tok.GroupID)
	}

	args = append(args, "--", request.PathValue("id"))

	//nolint:gosec // the arguments come from the test on this host
	output, err := exec.CommandContext(
		request.Context(), "evcore-csms", args...,
	).CombinedOutput()
	if err != nil {
		http.Error(writer, string(output), http.StatusInternalServerError)

		return
	}

	writer.WriteHeader(http.StatusNoContent)
}
