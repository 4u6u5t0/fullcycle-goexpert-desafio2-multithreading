#!/bin/bash

if [[ ! -e go.mod ]]; then
  go mod init busca-cep
fi

rm ./busca-cep 2> /dev/null
go build -o busca-cep .
