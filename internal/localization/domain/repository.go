package domain

import (
	"context"
	"errors"
)

var (
	ErrNotFound           = errors.New("resource not found")
	ErrValidationRequired = errors.New("validation required before publication")
)

type Repository interface {
	CreateTenant(context.Context, *Tenant) error
	GetTenant(context.Context, string) (*Tenant, error)
	CreateResource(context.Context, *Resource) error
	GetResource(context.Context, string) (*Resource, error)
	ListResources(context.Context, string) ([]Resource, error)
	SaveResource(context.Context, *Resource) error
	DeleteResource(context.Context, string) error
	DeleteEntry(context.Context, string, string) error
	ListEntries(context.Context, string) ([]Entry, error)
	SaveValidation(context.Context, *Validation) error
	LatestValidation(context.Context, string) (*Validation, error)
	SaveRelease(context.Context, *Release) error
	GetRelease(context.Context, string, string) (*Release, error)
}
type ObjectStore interface {
	Put(context.Context, string, []byte) error
	Get(context.Context, string) ([]byte, error)
}
type EventBus interface {
	Publish(context.Context, string, any) error
}
