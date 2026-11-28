// Package egress provides the RH HTTP client binder.
// The public tree always uses direct egress (no proxy pool / subscription).
package egress

import (
	"net/http"
	"time"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
	"github.com/trae/runninghub2api/internal/store"
)

const defaultTimeout = 120 * time.Second

// Session is a RH client. Node is always nil in the public tree.
type Session struct {
	Client *runninghub.Client
	Node   *store.EgressNode
}

// Manager builds direct RH clients (no proxy selection).
type Manager struct {
	Store *store.Store
}

func NewManager(st *store.Store) *Manager {
	return &Manager{Store: st}
}

func (m *Manager) NewClientForAccount(acc store.Account, baseURL string) (*Session, error) {
	client := runninghub.NewClient(baseURL)
	client.HTTP = &http.Client{Timeout: defaultTimeout}
	client.ApplyIdentity(acc.AnonymousID, acc.FingerprintJSON)
	return &Session{Client: client}, nil
}

func (m *Manager) Rebind(acc store.Account, baseURL string, _ *store.EgressNode, _ string) (*Session, error) {
	return m.NewClientForAccount(acc, baseURL)
}

func (m *Manager) MarkOK(_ *Session) {}

func (m *Manager) Do(acc store.Account, baseURL string, fn func(*runninghub.Client) error) error {
	sess, err := m.NewClientForAccount(acc, baseURL)
	if err != nil {
		return err
	}
	return fn(sess.Client)
}

func AttachHTTP(in *runninghub.RunInput, sess *Session) {
	if in == nil || sess == nil || sess.Client == nil {
		return
	}
	in.HTTP = sess.Client.HTTP
	if sess.Client.AnonymousID != "" {
		in.AnonymousID = sess.Client.AnonymousID
	}
}

func IsConnectivityError(err error) bool {
	return false
}
