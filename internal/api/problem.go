package api

import (
	"encoding/json"
	"net/http"
)

// invalidToken is the 401 for a missing or wrong token on routes that answer with problems.
func invalidToken() Problem {
	return Problem{
		Code:   ProblemCodeInvalidToken,
		Status: http.StatusUnauthorized,
		Title:  "invalid token",
	}
}

func writeProblem(w http.ResponseWriter, problem Problem) {
	body, _ := json.Marshal(problem) //nolint:errchkjson

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(int(problem.Status))
	_, _ = w.Write(body)
}
