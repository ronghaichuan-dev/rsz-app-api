package common

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	alioss "github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// TestDeleteVersionedOSSObject 验证分页删除只命中精确对象键，并在内容版本之后移除标记。
func TestDeleteVersionedOSSObject(t *testing.T) {
	const key = "task/avatar/image.png"
	var mu sync.Mutex
	var deleted []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		query := r.URL.Query()
		switch r.Method {
		case http.MethodGet:
			if query.Get("prefix") != key {
				t.Errorf("意外的列表前缀：%q", query.Get("prefix"))
			}
			page := alioss.ListObjectVersionsResult{}
			switch {
			case len(deleted) == 0:
				page.ObjectVersions = []alioss.ObjectVersionProperties{{Key: key, VersionId: "current", IsLatest: true}}
			case query.Get("version-id-marker") == "":
				page.IsTruncated, page.NextKeyMarker, page.NextVersionIdMarker = true, key, "current"
				page.ObjectVersions = []alioss.ObjectVersionProperties{{Key: key, VersionId: "current"}}
				page.ObjectDeleteMarkers = []alioss.ObjectDeleteMarkerProperties{{Key: key, VersionId: "marker", IsLatest: true}}
			default:
				page.ObjectVersions = []alioss.ObjectVersionProperties{
					{Key: key, VersionId: "null"},
					{Key: key + ".backup", VersionId: "unrelated"},
				}
			}
			w.Header().Set("Content-Type", "application/xml")
			if err := xml.NewEncoder(w).Encode(page); err != nil {
				t.Error(err)
			}
		case http.MethodDelete:
			deleted = append(deleted, r.URL.Path+"?"+query.Get("versionId"))
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("意外的 OSS 请求方法：%s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	client, err := alioss.New(server.URL, "test", "test", alioss.UseCname(true))
	if err != nil {
		t.Fatal(err)
	}
	bucket, err := client.Bucket("test-bucket")
	if err != nil {
		t.Fatal(err)
	}
	if err := deleteVersionedOSSObject(t.Context(), bucket, key); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()
	path := "/test-bucket/" + key
	want := []string{path + "?", path + "?current", path + "?null", path + "?marker"}
	if !slices.Equal(deleted, want) {
		t.Fatalf("删除请求为 %v，预期 %v", deleted, want)
	}
}
