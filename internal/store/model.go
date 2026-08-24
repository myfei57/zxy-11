package store

import "time"

// State machine constants shared across the object storage control plane.
const (
	BucketActive   = "active"
	BucketDeleting = "deleting"
	BucketPurged   = "purged"

	ObjectActive   = "active"
	ObjectArchived = "archived"
	ObjectDeleted  = "deleted"

	UploadCreated   = "created"
	UploadUploading = "uploading"
	UploadSealed    = "sealed"
	UploadMerged    = "merged"
	UploadAborted   = "aborted"

	ChunkPending = "pending"
	ChunkSealed  = "sealed"

	ReplicationPending   = "pending"
	ReplicationTransfer  = "transferring"
	ReplicationVerified  = "verified"
	ReplicationCompleted = "completed"
)

// Tenant is one storage tenant with its quota ledger.
type Tenant struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	UsedBytes   int64     `json:"used_bytes"`
	LimitBytes  int64     `json:"limit_bytes"`
	CreatedAt   time.Time `json:"created_at"`
}

// Bucket is one storage bucket owned by a tenant.
type Bucket struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Generation int       `json:"generation"`
	CreatedAt  time.Time `json:"created_at"`
	DeletedAt  time.Time `json:"deleted_at"`
}

// Object is one stored object with its version chain.
type Object struct {
	ID         string    `json:"id"`
	BucketID   string    `json:"bucket_id"`
	Key        string    `json:"key"`
	Generation int       `json:"generation"`
	Status     string    `json:"status"`
	Version    int       `json:"version"`
	Size       int64     `json:"size"`
	Checksum   string    `json:"checksum"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// UploadSession is one multipart upload session.
type UploadSession struct {
	ID        string    `json:"id"`
	BucketID  string    `json:"bucket_id"`
	Key       string    `json:"key"`
	Status    string    `json:"status"`
	TenantID  string    `json:"tenant_id"`
	Reserved  int64     `json:"reserved"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Chunk is one part of a multipart upload.
type Chunk struct {
	ID        string    `json:"id"`
	UploadID  string    `json:"upload_id"`
	Index     int       `json:"index"`
	Size      int64     `json:"size"`
	Checksum  string    `json:"checksum"`
	Status    string    `json:"status"`
	StoredAt  time.Time `json:"stored_at"`
}

// Manifest is the assembled object part list.
type Manifest struct {
	ObjectID  string   `json:"object_id"`
	UploadID  string   `json:"upload_id"`
	ChunkIDs  []string `json:"chunk_ids"`
	Size      int64    `json:"size"`
	Checksum  string   `json:"checksum"`
}

// Version is one entry of the object version chain.
type Version struct {
	ObjectID  string    `json:"object_id"`
	Number    int       `json:"number"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// LifecycleRule is one lifecycle policy rule of a bucket.
type LifecycleRule struct {
	ID          string `json:"id"`
	BucketID    string `json:"bucket_id"`
	Prefix      string `json:"prefix"`
	ArchiveDays int    `json:"archive_days"`
	ExpireDays  int    `json:"expire_days"`
}

// Replication records one cross-bucket replication task.
type Replication struct {
	ID           string    `json:"id"`
	ObjectID     string    `json:"object_id"`
	SourceBucket string    `json:"source_bucket"`
	TargetBucket string    `json:"target_bucket"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	CompletedAt  time.Time `json:"completed_at"`
}

// AuditEntry records one control-plane operation.
type AuditEntry struct {
	ID     string    `json:"id"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	Detail string    `json:"detail"`
	At     time.Time `json:"at"`
}
