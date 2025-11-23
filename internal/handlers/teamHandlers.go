package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"pr-manager/internal/models"
	"pr-manager/internal/service/postgres"
)

func CreateTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var team models.Team
		err = json.Unmarshal(data, &team)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.AddTeam(team)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}

}

func UpdateTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var team models.Team
		err = json.Unmarshal(data, &team)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.UpdateTeam(team)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func DeleteTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		teamIDStr := r.URL.Query().Get("id")
		if teamIDStr == "" {
			http.Error(w, "team id is required", http.StatusBadRequest)
			return
		}

		teamID, err := strconv.Atoi(teamIDStr)
		if err != nil {
			http.Error(w, "invalid team id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.DeleteTeam(teamID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func AddUserToTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		teamIDStr := r.URL.Query().Get("team_id")
		userIDStr := r.URL.Query().Get("user_id")

		if teamIDStr == "" || userIDStr == "" {
			http.Error(w, "team_id and user_id are required", http.StatusBadRequest)
			return
		}

		teamID, err := strconv.Atoi(teamIDStr)
		if err != nil {
			http.Error(w, "invalid team id", http.StatusBadRequest)
			return
		}

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.AddUserToTeam(teamID, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func RemoveUserFromTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		teamIDStr := r.URL.Query().Get("team_id")
		userIDStr := r.URL.Query().Get("user_id")

		if teamIDStr == "" || userIDStr == "" {
			http.Error(w, "team_id and user_id are required", http.StatusBadRequest)
			return
		}

		teamID, err := strconv.Atoi(teamIDStr)
		if err != nil {
			http.Error(w, "invalid team id", http.StatusBadRequest)
			return
		}

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, "invalid user id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.RemoveUserFromTeam(teamID, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func GetTeams(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		teams, err := conn.GetTeams()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(teams)
	}
}

func GetTeam(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		teamIDStr := r.URL.Query().Get("id")
		if teamIDStr == "" {
			http.Error(w, "team id is required", http.StatusBadRequest)
			return
		}

		teamID, err := strconv.Atoi(teamIDStr)
		if err != nil {
			http.Error(w, "invalid team id", http.StatusBadRequest)
			return
		}

		team, err := conn.GetTeamByID(teamID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(team)
	}
}
