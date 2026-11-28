package store

import "fmt"

// EgressNode is retained as a minimal type for account metadata compatibility.
// Proxy pool management is not included in the public tree.
type EgressNode struct {
	ID       int64  `json:"id"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Name     string `json:"name,omitempty"`
	Status   string `json:"status,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func (n EgressNode) Label() string {
	if n.Name != "" {
		return n.Name
	}
	if n.Host == "" {
		return ""
	}
	if n.Port > 0 {
		return fmt.Sprintf("%s:%d", n.Host, n.Port)
	}
	return n.Host
}

func (s *Store) GetEgress(id int64) (EgressNode, error) {
	_ = id
	return EgressNode{}, ErrNotFound
}
