package discoverymongo

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)
var arxivURL = regexp.MustCompile(`^https://arxiv\.org/abs/([0-9]{4}\.[0-9]{4,5})$`)

type publication struct {
	ID             string `json:"id" bson:"_id"`
	Kind           string `json:"kind" bson:"-"`
	Title          string `json:"title" bson:"title"`
	CanonicalURL   string `json:"canonical_url" bson:"canonical_url"`
	ArxivID        string `json:"arxiv_id,omitempty" bson:"-"`
	CurrentVersion int    `json:"current_version" bson:"current_version"`
	FirstSeenAt    string `json:"first_seen_at" bson:"first_seen_at"`
	LatestSeenAt   string `json:"latest_seen_at" bson:"latest_seen_at"`
	PublishedAt    string `json:"published_at,omitempty" bson:"published_at"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func NewReadHandler(db *mongo.Database, tenant, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, 405, map[string]string{"error": "method_not_allowed"})
			return
		}
		scheme, supplied, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || subtle.ConstantTimeCompare([]byte(supplied), []byte(token)) != 1 {
			writeJSON(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		switch {
		case r.URL.Path == "/v1/publications":
			listPublications(w, r, db, tenant)
		case strings.HasPrefix(r.URL.Path, "/v1/publications/"):
			getPublication(w, r, db, tenant, strings.TrimPrefix(r.URL.Path, "/v1/publications/"))
		case r.URL.Path == "/v1/sources":
			listSources(w, r, db, tenant)
		case r.URL.Path == "/v1/discovery/summary":
			summary(w, r, db, tenant)
		case r.URL.Path == "/v1/discovery/reviews":
			listReviews(w, r, db, tenant)
		case r.URL.Path == "/v1/discovery/timeline":
			timeline(w, r, db, tenant)
		default:
			writeJSON(w, 404, map[string]string{"error": "not_found"})
		}
	})
}

func listPublications(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant string) {
	params := r.URL.Query()
	limit, offset := 50, 0
	if params.Has("limit") {
		value, err := strconv.Atoi(params.Get("limit"))
		if err != nil || value < 1 || value > 200 {
			writeJSON(w, 400, map[string]string{"error": "invalid_limit"})
			return
		}
		limit = value
	}
	if params.Has("offset") {
		value, err := strconv.Atoi(params.Get("offset"))
		if err != nil || value < 0 || value > 10000 {
			writeJSON(w, 400, map[string]string{"error": "invalid_offset"})
			return
		}
		offset = value
	}
	kind := params.Get("kind")
	if kind != "" && kind != "paper" && kind != "article" {
		writeJSON(w, 400, map[string]string{"error": "invalid_kind"})
		return
	}
	sortBy := params.Get("sort")
	if sortBy != "" && sortBy != "observed" && sortBy != "published" {
		writeJSON(w, 400, map[string]string{"error": "invalid_sort"})
		return
	}
	query := strings.TrimSpace(params.Get("q"))
	if params.Has("q") && (len(query) < 2 || len(query) > 100 || limit > 50) {
		writeJSON(w, 400, map[string]string{"error": "invalid_query"})
		return
	}
	filter := bson.M{"tenant_id": tenant}
	if kind == "paper" {
		filter["canonical_url"] = bson.M{"$regex": "^https://arxiv\\.org/abs/"}
	}
	if kind == "article" {
		filter["canonical_url"] = bson.M{"$not": bson.M{"$regex": "^https://arxiv\\.org/abs/"}}
	}
	if query != "" {
		match := bson.A{bson.M{"title": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}}}
		if arxivURL.MatchString("https://arxiv.org/abs/" + query) {
			match = append(match, bson.M{"canonical_url": "https://arxiv.org/abs/" + query})
		}
		filter["$or"] = match
	}
	order := bson.D{{Key: "latest_seen_at", Value: -1}, {Key: "_id", Value: -1}}
	if sortBy == "published" {
		order = bson.D{{Key: "published_at", Value: -1}, {Key: "latest_seen_at", Value: -1}, {Key: "_id", Value: -1}}
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$sort", Value: bson.D{{Key: "observed_at", Value: -1}, {Key: "version_id", Value: -1}}}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: "$publication_id"}, {Key: "title", Value: bson.D{{Key: "$first", Value: "$title"}}}, {Key: "canonical_url", Value: bson.D{{Key: "$first", Value: "$canonical_url"}}}, {Key: "latest_seen_at", Value: bson.D{{Key: "$first", Value: "$observed_at"}}}, {Key: "first_seen_at", Value: bson.D{{Key: "$min", Value: "$observed_at"}}}, {Key: "published_at", Value: bson.D{{Key: "$max", Value: bson.D{{Key: "$ifNull", Value: bson.A{"$published_at", ""}}}}}}, {Key: "current_version", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
		{{Key: "$lookup", Value: bson.D{{Key: "from", Value: "publication_release_dates"}, {Key: "let", Value: bson.D{{Key: "record_id", Value: bson.D{{Key: "$concat", Value: bson.A{tenant + ":", "$_id"}}}}}}, {Key: "pipeline", Value: mongo.Pipeline{{{Key: "$match", Value: bson.D{{Key: "$expr", Value: bson.D{{Key: "$eq", Value: bson.A{"$_id", "$$record_id"}}}}}}}, {{Key: "$project", Value: bson.D{{Key: "published_at", Value: 1}, {Key: "_id", Value: 0}}}}}}, {Key: "as", Value: "legacy_date"}}}},
		{{Key: "$set", Value: bson.D{{Key: "published_at", Value: bson.D{{Key: "$cond", Value: bson.A{bson.D{{Key: "$ne", Value: bson.A{"$published_at", ""}}}, "$published_at", bson.D{{Key: "$ifNull", Value: bson.A{bson.D{{Key: "$arrayElemAt", Value: bson.A{"$legacy_date.published_at", 0}}}, ""}}}}}}}}}},
		{{Key: "$unset", Value: "legacy_date"}},
		{{Key: "$sort", Value: order}},
		{{Key: "$skip", Value: offset}}, {{Key: "$limit", Value: limit}},
	}
	cursor, err := db.Collection("publication_observations").Aggregate(r.Context(), pipeline)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
		return
	}
	defer cursor.Close(r.Context())
	items := make([]publication, 0, limit)
	for cursor.Next(r.Context()) {
		var item publication
		if err := cursor.Decode(&item); err != nil {
			writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
			return
		}
		classify(&item)
		items = append(items, item)
	}
	if cursor.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
		return
	}
	writeJSON(w, 200, items)
}

func classify(item *publication) {
	item.Kind = "article"
	if match := arxivURL.FindStringSubmatch(item.CanonicalURL); match != nil {
		item.Kind = "paper"
		item.ArxivID = match[1]
	}
}

func getPublication(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant, id string) {
	if !uuidPattern.MatchString(id) {
		writeJSON(w, 400, map[string]string{"error": "invalid_publication_id"})
		return
	}
	var observation struct {
		Title        string `bson:"title"`
		CanonicalURL string `bson:"canonical_url"`
		ObservedAt   string `bson:"observed_at"`
		PublishedAt  string `bson:"published_at"`
	}
	err := db.Collection("publication_observations").FindOne(r.Context(), bson.M{"tenant_id": tenant, "publication_id": id}, options.FindOne().SetSort(bson.D{{Key: "observed_at", Value: -1}})).Decode(&observation)
	if err == mongo.ErrNoDocuments {
		writeJSON(w, 404, map[string]string{"error": "publication_not_found"})
		return
	}
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
		return
	}
	if observation.PublishedAt == "" {
		var legacy struct {
			PublishedAt string `bson:"published_at"`
		}
		if err := db.Collection("publication_release_dates").FindOne(r.Context(), bson.M{"_id": tenant + ":" + id}).Decode(&legacy); err == nil {
			observation.PublishedAt = legacy.PublishedAt
		} else if err != mongo.ErrNoDocuments {
			writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
			return
		}
	}
	count, err := db.Collection("publication_observations").CountDocuments(r.Context(), bson.M{"tenant_id": tenant, "publication_id": id})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
		return
	}
	var first struct {
		ObservedAt string `bson:"observed_at"`
	}
	if err := db.Collection("publication_observations").FindOne(r.Context(), bson.M{"tenant_id": tenant, "publication_id": id}, options.FindOne().SetSort(bson.D{{Key: "observed_at", Value: 1}})).Decode(&first); err != nil {
		writeJSON(w, 503, map[string]string{"error": "catalog_unavailable"})
		return
	}
	item := publication{ID: id, Title: observation.Title, CanonicalURL: observation.CanonicalURL, FirstSeenAt: first.ObservedAt, LatestSeenAt: observation.ObservedAt, PublishedAt: observation.PublishedAt, CurrentVersion: int(count)}
	classify(&item)
	writeJSON(w, 200, item)
}

func listSources(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant string) {
	cursor, err := db.Collection("discovery_sources").Find(r.Context(), bson.M{"tenant_id": tenant}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}).SetLimit(50))
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "sources_unavailable"})
		return
	}
	defer cursor.Close(r.Context())
	items := make([]map[string]any, 0, 27)
	for cursor.Next(r.Context()) {
		var item struct {
			ID                  string     `bson:"_id"`
			Name                string     `bson:"name"`
			Enabled             bool       `bson:"enabled"`
			ConsecutiveFailures int        `bson:"consecutive_failures"`
			LastSuccessAt       *time.Time `bson:"last_success_at"`
		}
		if err := cursor.Decode(&item); err != nil {
			writeJSON(w, 503, map[string]string{"error": "sources_unavailable"})
			return
		}
		items = append(items, map[string]any{"id": item.ID, "name": item.Name, "enabled": item.Enabled, "consecutive_failures": item.ConsecutiveFailures, "last_success_at": item.LastSuccessAt})
	}
	if cursor.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "sources_unavailable"})
		return
	}
	writeJSON(w, 200, items)
}

func listReviews(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant string) {
	cursor, err := db.Collection("discovery_review_queue").Find(r.Context(),
		bson.M{"tenant_id": tenant}, options.Find().SetSort(bson.D{{Key: "queued_at", Value: -1}, {Key: "_id", Value: -1}}).SetLimit(50))
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "reviews_unavailable"})
		return
	}
	defer cursor.Close(r.Context())
	items := make([]map[string]any, 0, 50)
	for cursor.Next(r.Context()) {
		var item struct {
			PublicationID string    `bson:"publication_id"`
			VersionID     string    `bson:"version_id"`
			Title         string    `bson:"title"`
			URL           string    `bson:"url"`
			Source        string    `bson:"source"`
			Action        string    `bson:"action"`
			QueuedAt      time.Time `bson:"queued_at"`
		}
		if cursor.Decode(&item) != nil {
			writeJSON(w, 503, map[string]string{"error": "reviews_unavailable"})
			return
		}
		items = append(items, map[string]any{
			"publication_id": item.PublicationID, "publication_version_id": item.VersionID,
			"title": item.Title, "url": item.URL, "source": item.Source,
			"action": item.Action, "queued_at": item.QueuedAt,
		})
	}
	if cursor.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "reviews_unavailable"})
		return
	}
	writeJSON(w, 200, items)
}

func summary(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant string) {
	ctx := r.Context()
	versions, err := db.Collection("publication_observations").CountDocuments(ctx, bson.M{"tenant_id": tenant})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	// Count unique identities by their canonical source URL; this is bounded to
	// the current tenant and does not imply scientific verification.
	var values []string
	err = db.Collection("publication_observations").Distinct(ctx, "publication_id", bson.M{"tenant_id": tenant}).Decode(&values)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	var papers []string
	err = db.Collection("publication_observations").Distinct(ctx, "publication_id", bson.M{"tenant_id": tenant, "canonical_url": bson.M{"$regex": "^https://arxiv\\.org/abs/"}}).Decode(&papers)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	sources, err := db.Collection("discovery_sources").CountDocuments(ctx, bson.M{"tenant_id": tenant})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	errorsCount, err := db.Collection("discovery_sources").CountDocuments(ctx, bson.M{"tenant_id": tenant, "consecutive_failures": bson.M{"$gt": 0}})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	reviewCount, err := db.Collection("discovery_review_queue").CountDocuments(ctx, bson.M{"tenant_id": tenant})
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "summary_unavailable"})
		return
	}
	var latest struct {
		ObservedAt string `bson:"observed_at"`
	}
	_ = db.Collection("publication_observations").FindOne(ctx, bson.M{"tenant_id": tenant}, options.FindOne().SetSort(bson.D{{Key: "observed_at", Value: -1}})).Decode(&latest)
	writeJSON(w, 200, map[string]any{"publications": len(values), "papers": len(papers), "articles": len(values) - len(papers), "versions": versions, "review_items": reviewCount, "sources": sources, "source_errors": errorsCount, "runs": 0, "draft_reports": 0, "latest_seen_at": latest.ObservedAt})
}

type discoveryDay struct {
	Day      string `json:"day"`
	Papers   int64  `json:"papers"`
	Articles int64  `json:"articles"`
}

// timeline counts each publication identity once, on its first observed UTC
// day. Revisions do not increase the daily count. Mongo stores observed_at as
// normalized RFC3339 text, whose lexical order agrees with UTC time order.
func timeline(w http.ResponseWriter, r *http.Request, db *mongo.Database, tenant string) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	start := today.AddDate(0, 0, -13)
	end := today.AddDate(0, 0, 1)
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "tenant_id", Value: tenant}}}},
		{{Key: "$sort", Value: bson.D{{Key: "observed_at", Value: 1}, {Key: "version_id", Value: 1}}}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: "$publication_id"}, {Key: "first_seen_at", Value: bson.D{{Key: "$first", Value: "$observed_at"}}}, {Key: "canonical_url", Value: bson.D{{Key: "$first", Value: "$canonical_url"}}}}}},
		{{Key: "$match", Value: bson.D{{Key: "first_seen_at", Value: bson.D{{Key: "$gte", Value: start.Format(time.RFC3339)}, {Key: "$lt", Value: end.Format(time.RFC3339)}}}}}},
		{{Key: "$project", Value: bson.D{{Key: "day", Value: bson.D{{Key: "$substrBytes", Value: bson.A{"$first_seen_at", 0, 10}}}}, {Key: "paper", Value: bson.D{{Key: "$regexMatch", Value: bson.D{{Key: "input", Value: "$canonical_url"}, {Key: "regex", Value: `^https://arxiv\.org/abs/`}}}}}}}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: bson.D{{Key: "day", Value: "$day"}, {Key: "paper", Value: "$paper"}}}, {Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
	}
	cursor, err := db.Collection("publication_observations").Aggregate(r.Context(), pipeline)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "timeline_unavailable"})
		return
	}
	defer cursor.Close(r.Context())
	counts := map[string]*discoveryDay{}
	for cursor.Next(r.Context()) {
		var item struct {
			ID struct {
				Day   string `bson:"day"`
				Paper bool   `bson:"paper"`
			} `bson:"_id"`
			Count int64 `bson:"count"`
		}
		if cursor.Decode(&item) != nil {
			writeJSON(w, 503, map[string]string{"error": "timeline_unavailable"})
			return
		}
		day := counts[item.ID.Day]
		if day == nil {
			day = &discoveryDay{Day: item.ID.Day}
			counts[item.ID.Day] = day
		}
		if item.ID.Paper {
			day.Papers += item.Count
		} else {
			day.Articles += item.Count
		}
	}
	if cursor.Err() != nil {
		writeJSON(w, 503, map[string]string{"error": "timeline_unavailable"})
		return
	}
	out := make([]discoveryDay, 0, 14)
	for i := 0; i < 14; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		if count := counts[day]; count != nil {
			out = append(out, *count)
		} else {
			out = append(out, discoveryDay{Day: day})
		}
	}
	writeJSON(w, 200, out)
}
