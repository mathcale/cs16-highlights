// Package port declares what the clip list use cases need from the outside world.
package port

import "github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"

// Store persists one clip list per demo match. Load returns domain.ErrNotFound when nothing was
// saved for the key.
type Store interface {
	Load(key domain.ListKey) (domain.ClipList, error)
	Save(key domain.ListKey, list domain.ClipList) error
}
