package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"com.example.myapp/lib/model"
	"com.example.myapp/lib/repository"
	"com.example.myapp/lib/service"
	"com.example.myapp/pkg/dto"
	"com.example.myapp/pkg/logging"
)

var emptyUsersJSON = []byte("[]\n")
var errorResponseJSON = []byte(`{"error": "an error occurred. please try again later."}`)

// Users handles the /api/users endpoint.
func Users(svcLister service.UserLister, svcCreator service.UserCreator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet: // list users
			listUsers(svcLister, w, r)
		case http.MethodPost: // create user
			createUser(svcCreator, w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte(`{"error": "method not allowed"}`))
		}
	}
}

func listUsers(svc service.UserLister, w http.ResponseWriter, r *http.Request) {
	users, err := svc.List(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(errorResponseJSON)

		logging.LoggerFromContext(r.Context()).Error(
			"list users failed",
			logging.ErrorKey, err,
		)

		return
	}

	w.WriteHeader(http.StatusOK)
	if len(users) == 0 {
		_, _ = w.Write(emptyUsersJSON)

		return
	}

	respJSON, _ := json.Marshal(users)
	_, _ = w.Write(respJSON)
}

func createUser(svcCreator service.UserCreator, w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(errorResponseJSON)

		logging.LoggerFromContext(r.Context()).Error(
			"read request body failed",
			logging.ErrorKey, err,
		)

		return
	}

	var user dto.User
	if err := json.Unmarshal(body, &user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "invalid request body"}`))

		logging.LoggerFromContext(r.Context()).Error(
			"invalid request body",
			logging.ErrorKey, err,
		)

		return
	}

	createdUser, err := svcCreator.Create(r.Context(), user)
	if err != nil {
		if _, ok := errors.AsType[model.ErrValidation](err); ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "validation failed: ` + err.Error() + `"}`))

			logging.LoggerFromContext(r.Context()).Error(
				"validation failed for request body",
				logging.ErrorKey, err,
			)

			return
		}

		if _, ok := errors.AsType[repository.ErrDuplicate](err); ok {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error": "a user with the same email already exists"}`))

			logging.LoggerFromContext(r.Context()).Error(
				"duplicate user",
				logging.ErrorKey, err,
			)

			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(errorResponseJSON)

		logging.LoggerFromContext(r.Context()).Error(
			"create user failed",
			logging.ErrorKey, err,
		)

		return
	}

	respJSON, _ := json.Marshal(createdUser)
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(respJSON)
}
