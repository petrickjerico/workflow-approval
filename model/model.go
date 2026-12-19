package model

type Model struct{}

type DTO interface {
	ToModel() *Model
}
