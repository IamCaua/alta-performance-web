package main

import "fmt"

/*
Respostas do Diagnóstico:

01. Escalabilidade: É a capacidade do sistema de lidar com o crescimento de forma eficiente. Sendo assim, o salto de 2 segundos para 45 segundos indica que os recursos atingiram o gargalo e o sistema não conseguiu se expandir para acomodar o tráfego.

02. Confiabilidade: A confiabilidade garante que o sistema execute as funções esperadas com o nível de qualidade que o sistema precisar. Portanto, erros de concorrência que vazam dados sensíveis mostram que o software é frágil. O sistema falhou em sua promessa básica de segurança e isolamento de dados.

03. Manutenabilidade: É a facilidade com que um sistema pode ser alterado para corrigir defeitos, melhorar o desempenho ou adaptar-se a novos requisitos. A falta de documentação, o acoplamento excessivo e a demora nos testes são sintomas claros de dívida técnica acumulada, tornando o sistema rígido e perigoso de mexer.

*/

func main() {
	fmt.Println("Ambiente configurado por: Cauã Andrade")
	fmt.Println("Partiu Carnaval, mas como o mindser de Alta Perfomance!")
}
