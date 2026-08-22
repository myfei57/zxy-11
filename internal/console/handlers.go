package console

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"objectstore/internal/audit"
	"objectstore/internal/bucket"
	"objectstore/internal/chunk"
	"objectstore/internal/lifecycle"
	"objectstore/internal/object"
	"objectstore/internal/quota"
	"objectstore/internal/replicate"
	"objectstore/internal/tenant"
	"objectstore/internal/upload"
	"objectstore/internal/version"
)

var (
	errNotFound = &httpError{status: http.StatusNotFound, message: "not found"}
	errBadBody  = &httpError{status: http.StatusBadRequest, message: "bad request body"}
)

type httpError struct {
	status  int
	message string
}

func (e *httpError) Error() string {
	return e.message
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	if he, ok := err.(*httpError); ok {
		status = he.status
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func chiURL(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

func decodeBody(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func itoa(v int) string {
	return strconv.Itoa(v)
}

func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}

func (a *API) Stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Summarize())
}

func (a *API) ListTenants(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Tenants())
}

func (a *API) GetTenant(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	t, ok := a.state.Tenant(id)
	if !ok {
		writeErr(w, http.StatusNotFound, tenant.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tenant": t,
		"used":   a.state.TenantUsedBytes(id),
	})
}

func (a *API) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		LimitBytes  int64  `json:"limit_bytes"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	t, err := tenant.Create(a.state, body.Name, body.LimitBytes)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "tenant_create", t.ID, body.Name)
	writeJSON(w, http.StatusCreated, t)
}

func (a *API) SetTenantQuota(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	var body struct {
		LimitBytes int64 `json:"limit_bytes"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	if err := tenant.SetLimit(a.state, id, body.LimitBytes); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = quota.Reconcile(a.state, id)
	t, ok := a.state.Tenant(id)
	if !ok {
		writeErr(w, http.StatusNotFound, tenant.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (a *API) ListBuckets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Buckets())
}

func (a *API) GetBucket(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	b, ok := a.state.Bucket(id)
	if !ok {
		writeErr(w, http.StatusNotFound, bucket.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (a *API) CreateBucket(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TenantID string `json:"tenant_id"`
		Name     string `json:"name"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	b, err := bucket.Create(a.state, body.TenantID, body.Name)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "bucket_create", b.ID, body.Name)
	writeJSON(w, http.StatusCreated, b)
}

func (a *API) DeleteBucket(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	if err := bucket.Delete(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "bucket_delete", id, "purged")
	writeJSON(w, http.StatusOK, map[string]string{"status": "purged"})
}

func (a *API) RecreateBucket(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	b, err := bucket.Recreate(a.state, id)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "bucket_recreate", id, "gen "+itoa(b.Generation))
	writeJSON(w, http.StatusOK, b)
}

func (a *API) ListBucketObjects(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	writeJSON(w, http.StatusOK, bucket.ObjectsOf(a.state, id))
}

func (a *API) BucketStats(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	writeJSON(w, http.StatusOK, bucket.StatsOf(a.state, id))
}

func (a *API) ReadObject(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "objectID")
	m, chunks, err := object.Read(a.state, id)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"manifest": m,
		"chunks":   chunks,
	})
}

func (a *API) ListBucketVersions(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	writeJSON(w, http.StatusOK, version.ListForBucket(a.state, id))
}

func (a *API) CreateUpload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TenantID string `json:"tenant_id"`
		BucketID string `json:"bucket_id"`
		Key      string `json:"key"`
		Size     int64  `json:"size"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	u, err := upload.Create(a.state, body.TenantID, body.BucketID, body.Key, body.Size)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "upload_create", u.ID, body.Key)
	writeJSON(w, http.StatusCreated, u)
}

func (a *API) ListUploads(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Uploads())
}

func (a *API) GetUpload(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	u, ok := a.state.Upload(id)
	if !ok {
		writeErr(w, http.StatusNotFound, upload.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"upload": u,
		"parts":  chunk.Parts(a.state, id),
	})
}

func (a *API) PutPart(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	var body struct {
		Index int   `json:"index"`
		Size  int64 `json:"size"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	c, err := chunk.Put(a.state, id, body.Index, body.Size)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (a *API) SealUpload(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	if err := upload.Seal(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sealed"})
}

func (a *API) CompleteUpload(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	o, err := upload.Complete(a.state, id)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = audit.Record(a.state, "upload_complete", o.ID, id)
	writeJSON(w, http.StatusCreated, o)
}

func (a *API) AbortUpload(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	u, err := upload.Get(a.state, id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	if err := upload.Abort(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = quota.ReleaseReserved(a.state, u.TenantID, u.Reserved)
	_ = audit.Record(a.state, "upload_abort", id, "released "+itoa64(u.Reserved))
	writeJSON(w, http.StatusOK, map[string]string{"status": "aborted"})
}

func (a *API) ListRules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.AllRules())
}

func (a *API) AddRule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BucketID    string `json:"bucket_id"`
		Prefix      string `json:"prefix"`
		ArchiveDays int    `json:"archive_days"`
		ExpireDays  int    `json:"expire_days"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	rule, err := lifecycle.AddRule(a.state, body.BucketID, body.Prefix, body.ArchiveDays, body.ExpireDays)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (a *API) ArchiveObject(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "objectID")
	if err := lifecycle.Archive(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "archived"})
}

func (a *API) ListReplications(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.Replications())
}

func (a *API) PlanReplication(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ObjectID     string `json:"object_id"`
		SourceBucket string `json:"source_bucket"`
		TargetBucket string `json:"target_bucket"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadBody)
		return
	}
	task, err := replicate.Plan(a.state, body.ObjectID, body.SourceBucket, body.TargetBucket)
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (a *API) TransferReplication(w http.ResponseWriter, r *http.Request) {
	id := chiURL(r, "id")
	if err := replicate.Transfer(a.state, id); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	_ = replicate.Ack(a.state, id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "completed"})
}

func (a *API) ListAudit(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.state.RecentAudit(100))
}
