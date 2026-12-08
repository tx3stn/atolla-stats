package api

import (
	"encoding/json"
	"net/http"
)

func writeProblem(w http.ResponseWriter, problem Problem) {
	body, _ := json.Marshal(problem) //nolint:errchkjson

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(int(problem.Status))
	_, _ = w.Write(body)
}
