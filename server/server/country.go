package main

import "image/color"

type ContryStateT int;

const (
	CountryStateNormal = iota
);

type Country struct {
	Gold int64
	Wood int64
	Iron int64

	TerritorySize int
	CountryState ContryStateT
	Color color.RGBA
	Name string
	ID int
}

func CreateCountry(name string, color color.RGBA) (int, error) {
	return 0, nil;
}
