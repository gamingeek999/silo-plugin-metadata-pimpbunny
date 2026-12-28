package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"

	"github.com/gamingeek999/silo-plugin-metadata-pimpbunny/internal/pornhub"
	"github.com/gamingeek999/silo-plugin-metadata-pimpbunny/internal/provider"
)

func Test(t *testing.T) {
	const video = `{"duration":"10:00","video_id":"649b7f5a844cd","title":"A Long Day Out In Town","publish_date":"2023-07-16 08:24:20"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("id") {
			fmt.Fprintf(w, `{"video":%s}`, video)
			return
		}
		fmt.Fprintf(w, `{"videos":[%s,{"video_id":"6aac58a7b2f41","title":"Something Else"}]}`, video)
	}))
	defer srv.Close()
	s := &provider.Server{ID: "pimpbunny", Backend: backend{pornhub.New(srv.URL, 0)}}
	for query, year := range map[string]int32{
		"A Long Day Out In Town PimpBunny":   2023, // also on Pornhub
		"Jane Goes Shopping Alone PimpBunny": 0,
	} {
		r, err := s.Search(context.Background(), &pluginv1.SearchMetadataRequest{Query: query, ItemType: "movie"})
		if err != nil || len(r.Results) < 2 || r.Results[0].Year != year || r.Results[0].TitleAliases[0].Title != query {
			t.Fatalf("%s: %v %v", query, r, err)
		}
		m, err := s.GetMetadata(context.Background(), &pluginv1.GetMetadataRequest{ProviderId: r.Results[0].ProviderId, ItemType: "movie",
			FilePath: "/v/PB/Jane Sample/" + query + ".mp4"})
		if err != nil || m.Item.Year != year || m.Item.Title != r.Results[0].Title || len(m.Item.People) != 1 || m.Item.People[0].Name != "Jane Sample" {
			t.Fatalf("%s: %v %v", query, m, err)
		}
	}
	// Without the marker it is an offer for the Match dialog, never the match.
	r, err := s.Search(context.Background(), &pluginv1.SearchMetadataRequest{Query: "A Long Day Out In Town", ItemType: "movie"})
	if err != nil || len(r.Results) != 1 || r.Results[0].Title != "A Long Day Out In Town (PimpBunny)" || len(r.Results[0].TitleAliases) != 0 {
		t.Fatalf("%v %v", r, err)
	}
	m, err := s.GetMetadata(context.Background(), &pluginv1.GetMetadataRequest{ProviderId: r.Results[0].ProviderId, ItemType: "movie"})
	if err != nil || m.Item.Title != "A Long Day Out In Town" {
		t.Fatalf("%v %v", m, err)
	}
	if got := performer("/v/PB/A Title Without A Folder PimpBunny.mp4"); got != "" {
		t.Errorf("library folder taken for %q", got)
	}
	if _, err := manifest.LoadWithChecksum(manifestJSON, "0.1.2"); err != nil {
		t.Error(err)
	}
}
