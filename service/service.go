package service

import (
	checker "github.com/impruthvi/pulse-check-apis/checker/v1"
)

type Dependencies struct {
}

type Service interface {
	checker.CheckerServiceServer
}

type service struct {
	Dependencies
}

func New(deps Dependencies) Service {
	return &service{
		Dependencies: deps,
	}
}
