package codechef

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFetchProfileReadsMultipleRecentPagesAndEnrichesRatings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/alice":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><body><h1>Alice Chef</h1><p>Total Problems Solved: 2</p></body></html>`))
		case "/recent/user":
			page := r.URL.Query().Get("page")
			contentByPage := map[string]string{
				"0": `<table><tr><td>2026-05-01 20:15:00</td><td><a href="/START1/problems/EASYCC">Easy Chef</a></td><td><span title="accepted">accepted</span></td><td>C++17</td><td><a href="/viewsolution/100">view</a></td></tr></table>`,
				"1": `<table><tr><td>2026-04-30 20:15:00</td><td><a href="/START2/problems/HARDCC">Hard Chef</a></td><td><span title="accepted">accepted</span></td><td>Python 3</td><td><a href="/viewsolution/101">view</a></td></tr></table>`,
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"max_page": 2,
				"content":  contentByPage[page],
			})
		case "/api/list/problems":
			code := r.URL.Query().Get("search")
			ratings := map[string]string{
				"EASYCC": "900",
				"HARDCC": "2100",
			}
			_ = json.NewEncoder(w).Encode(problemCatalogResponse{
				Status: "success",
				Data: []problemCatalogEntry{{
					Code:             code,
					Name:             code,
					DifficultyRating: ratings[code],
				}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL
	client.SetProblemRatingEnrichmentEnabled(true)

	profile, err := client.FetchProfile(context.Background(), "alice")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}
	if len(profile.RecentSubmissions) != 2 {
		t.Fatalf("RecentSubmissions length = %d, want 2: %#v", len(profile.RecentSubmissions), profile.RecentSubmissions)
	}
	if profile.RecentSubmissions[0].ProblemRating == nil || *profile.RecentSubmissions[0].ProblemRating != 900 {
		t.Fatalf("unexpected first rating: %#v", profile.RecentSubmissions[0])
	}
	if profile.RecentSubmissions[1].ProblemRating == nil || *profile.RecentSubmissions[1].ProblemRating != 2100 {
		t.Fatalf("unexpected second rating: %#v", profile.RecentSubmissions[1])
	}
}

func TestFetchProfileSkipsDifficultyEnrichmentByDefault(t *testing.T) {
	var recentPageOneCalls int32
	var ratingLookupCalls int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/alice":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<html><body><h1>Alice Chef</h1><p>Total Problems Solved: 1</p></body></html>`))
		case "/recent/user":
			if r.URL.Query().Get("page") == "1" {
				atomic.AddInt32(&recentPageOneCalls, 1)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"max_page": 2,
				"content":  `<table><tr><td>2026-05-01 20:15:00</td><td><a href="/START1/problems/EASYCC">Easy Chef</a></td><td><span title="accepted">accepted</span></td><td>C++17</td><td><a href="/viewsolution/100">view</a></td></tr></table>`,
			})
		case "/api/list/problems":
			atomic.AddInt32(&ratingLookupCalls, 1)
			http.Error(w, "rating lookup should be disabled", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL

	profile, err := client.FetchProfile(context.Background(), "alice")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}
	if len(profile.RecentSubmissions) != 1 {
		t.Fatalf("RecentSubmissions length = %d, want 1", len(profile.RecentSubmissions))
	}
	if profile.RecentSubmissions[0].ProblemRating != nil {
		t.Fatalf("ProblemRating = %v, want nil", *profile.RecentSubmissions[0].ProblemRating)
	}
	if atomic.LoadInt32(&recentPageOneCalls) != 0 {
		t.Fatalf("page 1 calls = %d, want 0", recentPageOneCalls)
	}
	if atomic.LoadInt32(&ratingLookupCalls) != 0 {
		t.Fatalf("rating lookup calls = %d, want 0", ratingLookupCalls)
	}
}
