package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"pr-manager/internal/models"
	"pr-manager/internal/service/postgres"
	"strconv"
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

		// Check PR status - cannot modify reviewers for merged PR
		status, err := conn.GetPRStatus(prID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if status == "MERGED" {
			http.Error(w, "cannot add reviewer to merged PR", http.StatusForbidden)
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

		// Check PR status - cannot modify reviewers for merged PR
		status, err := conn.GetPRStatus(prID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if status == "MERGED" {
			http.Error(w, "cannot remove reviewer from merged PR", http.StatusForbidden)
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

func ReassignReviewer(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		prIDStr := r.URL.Query().Get("pr_id")
		oldReviewerIDStr := r.URL.Query().Get("old_reviewer_id")

		if prIDStr == "" || oldReviewerIDStr == "" {
			http.Error(w, "pr_id and old_reviewer_id are required", http.StatusBadRequest)
			return
		}

		prID, err := strconv.Atoi(prIDStr)
		if err != nil {
			http.Error(w, "invalid pr id", http.StatusBadRequest)
			return
		}

		oldReviewerID, err := strconv.Atoi(oldReviewerIDStr)
		if err != nil {
			http.Error(w, "invalid reviewer id", http.StatusBadRequest)
			return
		}

		// service logic
		err = conn.ReassignReviewer(prID, oldReviewerID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}

}

func GetPullRequests(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		pullRequests, err := conn.GetPullRequests()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pullRequests)
	}
}

func GetPullRequest(conn *postgres.Connection) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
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

		pr, err := conn.GetPullRequestByID(prID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pr)
	}
}
