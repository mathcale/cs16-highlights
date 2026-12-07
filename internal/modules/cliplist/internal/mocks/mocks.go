package mocks

import (
	"github.com/stretchr/testify/mock"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
)

type Store struct{ mock.Mock }

func (m *Store) Load(key domain.ListKey) (domain.ClipList, error) {
	args := m.Called(key)
	list, _ := args.Get(0).(domain.ClipList)

	return list, args.Error(1)
}

func (m *Store) Save(key domain.ListKey, list domain.ClipList) error {
	return m.Called(key, list).Error(0)
}

func (m *Store) List(known []string) ([]domain.Project, error) {
	args := m.Called(known)
	projects, _ := args.Get(0).([]domain.Project)

	return projects, args.Error(1)
}

func (m *Store) Delete(demoPath string) error {
	return m.Called(demoPath).Error(0)
}
