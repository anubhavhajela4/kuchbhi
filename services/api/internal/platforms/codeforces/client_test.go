package codeforces

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchProfileCachesProblemsetAndOmitsItFromRawPayload(t *testing.T) {
	var problemsetCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user.info":
			handle := r.URL.Query().Get("handles")
			writeCodeforcesEnvelope(t, w, []userInfo{{Handle: handle}})
		case "/user.status":
			writeCodeforcesEnvelope(t, w, []userStatusSubmission{{
				ID:                  1,
				Verdict:             "OK",
				ProgrammingLanguage: "Go",
				CreationTimeSeconds: 1700000000,
				Problem: Problem{
					ContestID: 1000,
					Index:     "A",
					Name:      "Cached Problem",
				},
			}})
		case "/user.rating":
			writeCodeforcesEnvelope(t, w, []RatingChange{})
		case "/problemset.problems":
			atomic.AddInt32(&problemsetCalls, 1)
			rating := 800
			writeCodeforcesEnvelope(t, w, problemsetResponse{
				Problems: []Problem{{
					ContestID: 1000,
					Index:     "A",
					Name:      "Cached Problem",
					Rating:    &rating,
					Tags:      []string{"implementation"},
				}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(server.Client())
	client.baseURL = server.URL
	client.problemsetCacheTTL = time.Hour

	first, err := client.FetchProfile(context.Background(), "alice")
	if err != nil {
		t.Fatalf("first FetchProfile returned error: %v", err)
	}
	second, err := client.FetchProfile(context.Background(), "bob")
	if err != nil {
		t.Fatalf("second FetchProfile returned error: %v", err)
	}

	if calls := atomic.LoadInt32(&problemsetCalls); calls != 1 {
		t.Fatalf("problemset calls = %d, want 1", calls)
	}
	if first.Submissions[0].ProblemRating == nil || *first.Submissions[0].ProblemRating != 800 {
		t.Fatalf("first submission was not enriched from problemset: %#v", first.Submissions[0])
	}
	if len(second.Submissions[0].Tags) != 1 || second.Submissions[0].Tags[0] != "implementation" {
		t.Fatalf("second submission was not enriched from cached problemset: %#v", second.Submissions[0])
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(first.RawPayload, &raw); err != nil {
		t.Fatalf("decode raw payload: %v", err)
	}
	if _, ok := raw["problemset"]; ok {
		t.Fatalf("raw payload should not include full problemset: %s", string(first.RawPayload))
	}
	if _, ok := raw["problemsetMeta"]; !ok {
		t.Fatalf("raw payload missing problemset metadata: %s", string(first.RawPayload))
	}
}

func TestFetchProfileContinuesWhenProblemsetFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user.info":
			writeCodeforcesEnvelope(t, w, []userInfo{{Handle: "alice"}})
		case "/user.status":
			rating := 900
			writeCodeforcesEnvelope(t, w, []userStatusSubmission{{
				ID:                  1,
				Verdict:             "OK",
				ProgrammingLanguage: "Go",
				CreationTimeSeconds: 1700000000,
				Problem: Problem{
					ContestID: 1000,
					Index:     "A",
					Name:      "User Status Problem",
					Rating:    &rating,
					Tags:      []string{"implementation"},
				},
			}})
		case "/user.rating":
			writeCodeforcesEnvelope(t, w, []RatingChange{})
		case "/problemset.problems":
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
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
	if len(profile.Submissions) != 1 {
		t.Fatalf("submissions length = %d, want 1", len(profile.Submissions))
	}
	if profile.Submissions[0].ProblemRating == nil || *profile.Submissions[0].ProblemRating != 900 {
		t.Fatalf("submission should keep user.status problem rating: %#v", profile.Submissions[0])
	}
	if len(profile.Submissions[0].Tags) != 1 || profile.Submissions[0].Tags[0] != "implementation" {
		t.Fatalf("submission should keep user.status problem tags: %#v", profile.Submissions[0])
	}

	var raw struct {
		ProblemsetMeta struct {
			ProblemCount int    `json:"problemCount"`
			FetchError   string `json:"fetchError"`
		} `json:"problemsetMeta"`
	}
	if err := json.Unmarshal(profile.RawPayload, &raw); err != nil {
		t.Fatalf("decode raw payload: %v", err)
	}
	if raw.ProblemsetMeta.ProblemCount != 0 {
		t.Fatalf("problem count = %d, want 0", raw.ProblemsetMeta.ProblemCount)
	}
	if raw.ProblemsetMeta.FetchError == "" {
		t.Fatalf("problemset fetch error should be recorded: %s", string(profile.RawPayload))
	}
}

func TestFetchProfilePaginatesUserStatus(t *testing.T) {
	var statusCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user.info":
			writeCodeforcesEnvelope(t, w, []userInfo{{Handle: "alice"}})
		case "/user.status":
			atomic.AddInt32(&statusCalls, 1)
			from := r.URL.Query().Get("from")
			switch from {
			case "1":
				writeCodeforcesEnvelope(t, w, makeUserStatusPage(1, userStatusPageSize))
			case "10001":
				writeCodeforcesEnvelope(t, w, makeUserStatusPage(10001, 1))
			default:
				t.Fatalf("unexpected user.status from query: %s", from)
			}
		case "/user.rating":
			writeCodeforcesEnvelope(t, w, []RatingChange{})
		case "/problemset.problems":
			writeCodeforcesEnvelope(t, w, problemsetResponse{})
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
	if calls := atomic.LoadInt32(&statusCalls); calls != 2 {
		t.Fatalf("user.status calls = %d, want 2", calls)
	}
	if len(profile.Submissions) != userStatusPageSize+1 {
		t.Fatalf("submissions length = %d, want %d", len(profile.Submissions), userStatusPageSize+1)
	}
}

func makeUserStatusPage(startID int, count int) []userStatusSubmission {
	submissions := make([]userStatusSubmission, count)
	for index := range submissions {
		submissionID := int64(startID + index)
		submissions[index] = userStatusSubmission{
			ID:                  submissionID,
			Verdict:             "OK",
			ProgrammingLanguage: "Go",
			CreationTimeSeconds: 1700000000 + submissionID,
			Problem: Problem{
				ContestID: 1000,
				Index:     "A",
				Name:      "Paged Problem",
			},
		}
	}

	return submissions
}

func writeCodeforcesEnvelope(t *testing.T, w http.ResponseWriter, result any) {
	t.Helper()
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if err := json.NewEncoder(w).Encode(apiResponseEnvelope{
		Status: "OK",
		Result: payload,
	}); err != nil {
		t.Fatalf("encode envelope: %v", err)
	}
}
