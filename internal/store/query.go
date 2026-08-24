package store

// BucketObjects returns objects of a bucket in all states (for purge).
func (s *State) BucketObjects(bucketID string) []*Object {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Object
	for _, o := range s.objects {
		if o.BucketID == bucketID {
			out = append(out, o)
		}
	}
	return out
}

// ActiveUploads returns non-terminal upload sessions.
func (s *State) ActiveUploads() []*UploadSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*UploadSession
	for _, u := range s.uploads {
		if u.Status == UploadCreated || u.Status == UploadUploading || u.Status == UploadSealed {
			out = append(out, u)
		}
	}
	return out
}

// TenantUsedBytes recomputes the tenant used bytes from object sizes.
func (s *State) TenantUsedBytes(tenantID string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var total int64
	for _, o := range s.objects {
		if o.Status == ObjectDeleted {
			continue
		}
		if b, ok := s.buckets[o.BucketID]; ok && b.TenantID == tenantID {
			total += o.Size
		}
	}
	return total
}

// StorageStats is the high-level control-plane statistics snapshot.
type StorageStats struct {
	Tenants  int `json:"tenants"`
	Buckets  int `json:"buckets"`
	Objects  int `json:"objects"`
	Uploads  int `json:"uploads"`
	Active   int `json:"active_objects"`
	Archived int `json:"archived_objects"`
	Deleted  int `json:"deleted_objects"`
	UsedBytes int64 `json:"used_bytes"`
}

// Summarize builds a StorageStats snapshot from the state.
func (s *State) Summarize() StorageStats {
	objects := s.Objects()
	var active, archived, deleted int
	var used int64
	for _, o := range objects {
		used += o.Size
		switch o.Status {
		case ObjectActive:
			active++
		case ObjectArchived:
			archived++
		case ObjectDeleted:
			deleted++
		}
	}
	return StorageStats{
		Tenants:   len(s.Tenants()),
		Buckets:   len(s.Buckets()),
		Objects:   len(objects),
		Uploads:   len(s.ActiveUploads()),
		Active:    active,
		Archived:  archived,
		Deleted:   deleted,
		UsedBytes: used,
	}
}
