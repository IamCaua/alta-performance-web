package contas

import "fmt"

type Conta struct {
    Titular string
    Saldo   float64
}

func (c *Conta) Depositar(valor float64) {
    if valor > 0 {
        c.Saldo += valor
        fmt.Printf("Depósito de R$ %.2f realizado com sucesso!\n", valor)
    } else {
        fmt.Println("Erro: O valor do depósito deve ser positivo.")
    }
}

func (c *Conta) Sacar(valor float64) {
    if valor > 0 && valor <= c.Saldo {
        c.Saldo -= valor
        fmt.Printf("Saque de R$ %.2f realizado com sucesso!\n", valor)
    } else if valor > c.Saldo {
        fmt.Println("Erro: Saldo insuficiente.")
    } else {
        fmt.Println("Erro: Valor de saque inválido.")
    }
}
