//go:build ignore

package main

import (
	"fmt"

	"my-go-project/internal/domain"
	"my-go-project/internal/repository"
	"my-go-project/internal/service"
)

func main() {
	repo := repository.NewTextArtRepository()
	svc := service.NewArtService(repo)
	res, err := svc.Execute(domain.Request{Mode: domain.ModeDecode, Input: "[3 A][2 B]"})
	if err != nil {
		fmt.Println("Error")
		return
	}
	fmt.Println(res.Output)
}
