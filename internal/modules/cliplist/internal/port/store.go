// Package port declares what the clip list use cases need from the outside world.
package port

import "github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"

type Store interface {
	Load(key domain.ListKey) (domain.ClipList, error)
	Save(key domain.ListKey, list domain.ClipList) error
	List(known []string) ([]domain.Project, error)
	Delete(demoPath string) error
}
