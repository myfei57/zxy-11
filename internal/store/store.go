package store

import (
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// State is the central in-memory plus file-backed registry.
type State struct {
	mu          sync.RWMutex
	root        string
	tenants     map[string]*Tenant
	buckets     map[string]*Bucket
	objects     map[string]*Object
	uploads     map[string]*UploadSession
	chunks      map[string]*Chunk
	manifests   map[string]*Manifest
	versions    map[string]*Version
	rules       map[string]*LifecycleRule
	replications map[string]*Replication
	audit       map[string]*AuditEntry
}

// NewState creates a State rooted at dir.
func NewState(dir string) *State {
	return &State{
		root:         dir,
		tenants:      make(map[string]*Tenant),
		buckets:      make(map[string]*Bucket),
		objects:      make(map[string]*Object),
		uploads:      make(map[string]*UploadSession),
		chunks:       make(map[string]*Chunk),
		manifests:    make(map[string]*Manifest),
		versions:     make(map[string]*Version),
		rules:        make(map[string]*LifecycleRule),
		replications: make(map[string]*Replication),
		audit:        make(map[string]*AuditEntry),
	}
}

// Root returns the state root directory.
func (s *State) Root() string {
	return s.root
}

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (s *State) PutTenant(t *Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tenants[t.ID] = t
	return SaveJSON(filepath.Join(s.root, "tenants", t.ID+".json"), t)
}

func (s *State) Tenant(id string) (*Tenant, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tenants[id]
	return t, ok
}

func (s *State) Tenants() []*Tenant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Tenant, 0, len(s.tenants))
	for _, k := range sortedKeys(s.tenants) {
		out = append(out, s.tenants[k])
	}
	return out
}

func (s *State) PutBucket(b *Bucket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buckets[b.ID] = b
	return SaveJSON(filepath.Join(s.root, "buckets", b.ID+".json"), b)
}

func (s *State) Bucket(id string) (*Bucket, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.buckets[id]
	return b, ok
}

func (s *State) Buckets() []*Bucket {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Bucket, 0, len(s.buckets))
	for _, k := range sortedKeys(s.buckets) {
		out = append(out, s.buckets[k])
	}
	return out
}

func (s *State) PutObject(o *Object) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[o.ID] = o
	return SaveJSON(filepath.Join(s.root, "objects", o.ID+".json"), o)
}

// RemoveObject deletes an object record from the registry and from disk.
// The in-memory record is dropped only after the object file is gone, so a
// crash never leaves the file orphaned with no registry entry pointing at it.
func (s *State) RemoveObject(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(filepath.Join(s.root, "objects", id+".json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	delete(s.objects, id)
	return nil
}

func (s *State) Object(id string) (*Object, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.objects[id]
	return o, ok
}

func (s *State) Objects() []*Object {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Object, 0, len(s.objects))
	for _, k := range sortedKeys(s.objects) {
		out = append(out, s.objects[k])
	}
	return out
}

func (s *State) ObjectsInBucket(bucketID string) []*Object {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Object
	for _, o := range s.objects {
		if o.BucketID == bucketID && o.Status != ObjectDeleted {
			out = append(out, o)
		}
	}
	return out
}

func (s *State) PutUpload(u *UploadSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.uploads[u.ID] = u
	return SaveJSON(filepath.Join(s.root, "uploads", u.ID+".json"), u)
}

func (s *State) Upload(id string) (*UploadSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.uploads[id]
	return u, ok
}

func (s *State) Uploads() []*UploadSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*UploadSession, 0, len(s.uploads))
	for _, k := range sortedKeys(s.uploads) {
		out = append(out, s.uploads[k])
	}
	return out
}

func (s *State) PutChunk(c *Chunk) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chunks[c.ID] = c
	return SaveJSON(filepath.Join(s.root, "chunks", c.ID+".json"), c)
}

func (s *State) Chunk(id string) (*Chunk, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.chunks[id]
	return c, ok
}

func (s *State) ChunksForUpload(uploadID string) []*Chunk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Chunk
	for _, c := range s.chunks {
		if c.UploadID == uploadID {
			out = append(out, c)
		}
	}
	return out
}

func (s *State) PutManifest(m *Manifest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.manifests[m.ObjectID] = m
	return nil
}

func (s *State) Manifest(objectID string) (*Manifest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.manifests[objectID]
	return m, ok
}

func (s *State) PutVersion(v *Version) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[v.ObjectID+"#"+itoa(v.Number)] = v
	return SaveJSON(filepath.Join(s.root, "versions", v.ObjectID+"-"+itoa(v.Number)+".json"), v)
}

// PutRule stores a lifecycle rule.
func (s *State) PutRule(r *LifecycleRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules[r.ID] = r
	return nil
}

// PutReplication stores a replication task.
func (s *State) PutReplication(r *Replication) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replications[r.ID] = r
	return nil
}

// Replication returns a replication task by id.
func (s *State) Replication(id string) (*Replication, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.replications[id]
	return r, ok
}

// Replications returns all replication tasks.
func (s *State) Replications() []*Replication {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Replication, 0, len(s.replications))
	for _, k := range sortedKeys(s.replications) {
		out = append(out, s.replications[k])
	}
	return out
}

// RulesForBucket returns lifecycle rules of a bucket.
func (s *State) RulesForBucket(bucketID string) []*LifecycleRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*LifecycleRule
	for _, r := range s.rules {
		if r.BucketID == bucketID {
			out = append(out, r)
		}
	}
	return out
}

// AllRules returns every lifecycle rule.
func (s *State) AllRules() []*LifecycleRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*LifecycleRule, 0, len(s.rules))
	for _, k := range sortedKeys(s.rules) {
		out = append(out, s.rules[k])
	}
	return out
}

func (s *State) Version(objectID string, number int) (*Version, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.versions[objectID+"#"+itoa(number)]
	return v, ok
}

func (s *State) VersionsForObject(objectID string) []*Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Version
	for _, v := range s.versions {
		if v.ObjectID == objectID {
			out = append(out, v)
		}
	}
	return out
}

// AllVersions returns every version record.
func (s *State) AllVersions() []*Version {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Version, 0, len(s.versions))
	for _, k := range sortedKeys(s.versions) {
		out = append(out, s.versions[k])
	}
	return out
}

// PutAudit stores an audit entry.
func (s *State) PutAudit(e *AuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit[e.ID] = e
	return SaveJSON(filepath.Join(s.root, "audit", e.ID+".json"), e)
}

// AuditEntries returns all audit entries.
func (s *State) AuditEntries() []*AuditEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*AuditEntry, 0, len(s.audit))
	for _, k := range sortedKeys(s.audit) {
		out = append(out, s.audit[k])
	}
	return out
}

// RecentAudit returns the most recent audit entries.
func (s *State) RecentAudit(limit int) []*AuditEntry {
	all := s.AuditEntries()
	if len(all) <= limit {
		return all
	}
	return all[len(all)-limit:]
}
