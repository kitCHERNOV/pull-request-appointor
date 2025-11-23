package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"pr-manager/internal/models"
	"pr-manager/internal/service/postgres"
)

func CreatePullRequest(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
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

		var pr models.PullRequest
		err = json.Unmarshal(data, &pr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.AddPullRequest(pr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Automatically assign reviewers from author's team
		err = conn.AssignReviewersAutomatically(pr.ID, pr.AuthorID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}

}

func UpdatePullRequest(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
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

		var pr models.PullRequest
		err = json.Unmarshal(data, &pr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.UpdatePullRequest(pr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func DeletePullRequest(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		prIDStr := r.URL.Query().Get("id")
		if prIDStr == "" {
			http.Error(w, "pull request id is required", http.StatusBadRequest)
			return
		}

		prID, err := strconv.Atoi(prIDStr)
		if err != nil {
			http.Error(w, "invalid pull request id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.DeletePullRequest(prID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func AddReviewerToPR(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		prIDStr := r.URL.Query().Get("pr_id")
		reviewerIDStr := r.URL.Query().Get("reviewer_id")
		reviewOrderStr := r.URL.Query().Get("review_order")

		if prIDStr == "" || reviewerIDStr == "" || reviewOrderStr == "" {
			http.Error(w, "pr_id, reviewer_id and review_order are required", http.StatusBadRequest)
			return
		}

		prID, err := strconv.Atoi(prIDStr)
		if err != nil {
			http.Error(w, "invalid pr id", http.StatusBadRequest)
			return
		}

		reviewerID, err := strconv.Atoi(reviewerIDStr)
		if err != nil {
			http.Error(w, "invalid reviewer id", http.StatusBadRequest)
			return
		}

		reviewOrder, err := strconv.Atoi(reviewOrderStr)
		if err != nil {
			http.Error(w, "invalid review order", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.AddReviewerToPR(prID, reviewerID, reviewOrder)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func RemoveReviewerFromPR(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		prIDStr := r.URL.Query().Get("pr_id")
		reviewerIDStr := r.URL.Query().Get("reviewer_id")

		if prIDStr == "" || reviewerIDStr == "" {
			http.Error(w, "pr_id and reviewer_id are required", http.StatusBadRequest)
			return
		}

		prID, err := strconv.Atoi(prIDStr)
		if err != nil {
			http.Error(w, "invalid pr id", http.StatusBadRequest)
			return
		}

		reviewerID, err := strconv.Atoi(reviewerIDStr)
		if err != nil {
			http.Error(w, "invalid reviewer id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.RemoveReviewerFromPR(prID, reviewerID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}
