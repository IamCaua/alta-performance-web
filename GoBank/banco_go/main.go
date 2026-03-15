package main

import (
    "fmt"
    "meu_banco/contabilidade"
)

func main() {
    
    minhaConta := contas.Conta{Titular: "Cauã", Saldo: 500.00}

    fmt.Printf("Bem-vindo, %s! Saldo atual: R$ %.2f\n", minhaConta.Titular, minhaConta.Saldo)

    minhaConta.Depositar(250.50)

    minhaConta.Sacar(100.00)

    minhaConta.Sacar(1000.00)

    fmt.Printf("Saldo final: R$ %.2f\n", minhaConta.Saldo)
}