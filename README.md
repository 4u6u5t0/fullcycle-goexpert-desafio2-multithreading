Desafio Multithreading - Busca de CEP
=================================================================================
Sistema que consulta o endereço de um CEP nas APIs:
- [BrasilAPI](https://brasilapi.com.br)
- [ViaCEP](https://viacep.com.br)

simultaneamente, aceitando apenas a resposta mais rápida. (com timeput de 1s)


## Pré-requisitos
- Go 1.25+


## Como baixar e compilar
```bash
git clone https://github.com/4u6u5t0/fullcycle-goexpert-desafio2-multithreading.git
cd fullcycle-goexpert-desafio2-multithreading

./build.sh
```


## Como testar

#### forma rápida
```bash
./run.sh
```

#### testes detalhados
```bash
./test.sh
```

### Exemplo de saída
Praça da Sé
```
$ ./run.sh 01001-000
CEP retorna de: BrasilAPI
CEP: 01001000
Logradouro: Praça da Sé
Bairro: Se
Cidade: São Paulo
UF: SP
```
