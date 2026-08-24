package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"objectstore/internal/store"
)

// API exposes the object storage control plane over HTTP.
type API struct {
	state *store.State
}

// NewAPI builds the HTTP handler for the control plane.
func NewAPI(state *store.State) http.Handler {
	api := &API{state: state}
	r := chi.NewRouter()
	r.Get("/", api.IndexPage)
	r.Get("/console/buckets", api.BucketsPage)
	r.Get("/console/uploads", api.UploadsPage)
	r.Get("/console/lifecycle", api.LifecyclePage)
	r.Get("/console/audit", api.AuditPage)

	r.Get("/api/stats", api.Stats)
	r.Get("/api/tenants", api.ListTenants)
	r.Get("/api/tenants/{id}", api.GetTenant)
	r.Post("/api/tenants", api.CreateTenant)
	r.Put("/api/tenants/{id}/quota", api.SetTenantQuota)

	r.Get("/api/buckets", api.ListBuckets)
	r.Get("/api/buckets/{id}", api.GetBucket)
	r.Post("/api/buckets", api.CreateBucket)
	r.Post("/api/buckets/{id}/delete", api.DeleteBucket)
	r.Post("/api/buckets/{id}/recreate", api.RecreateBucket)
	r.Get("/api/buckets/{id}/objects", api.ListBucketObjects)
	r.Get("/api/buckets/{id}/stats", api.BucketStats)
	r.Get("/api/buckets/{id}/versions", api.ListBucketVersions)
	r.Get("/api/objects/{objectID}", api.ReadObject)

	r.Post("/api/uploads", api.CreateUpload)
	r.Get("/api/uploads", api.ListUploads)
	r.Get("/api/uploads/{id}", api.GetUpload)
	r.Post("/api/uploads/{id}/parts", api.PutPart)
	r.Post("/api/uploads/{id}/seal", api.SealUpload)
	r.Post("/api/uploads/{id}/complete", api.CompleteUpload)
	r.Post("/api/uploads/{id}/abort", api.AbortUpload)

	r.Get("/api/rules", api.ListRules)
	r.Post("/api/rules", api.AddRule)
	r.Post("/api/lifecycle/archive/{objectID}", api.ArchiveObject)

	r.Get("/api/replications", api.ListReplications)
	r.Post("/api/replications", api.PlanReplication)
	r.Post("/api/replications/{id}/transfer", api.TransferReplication)

	r.Get("/api/audit", api.ListAudit)
	return r
}
