# Premissas e regras de negócios que devem ser obedecidas:
 - Cada caminhão parte da filial com a informação do tipo de grão que buscará em uma fazenda.
 - No retorno à filial, o caminhão é direcionado para a doca e passa pela pesagem na balança.
 - Enquanto houver um caminhão sobre a balança, o ESP32 enviará medições para o servidor da empresa a cada 100ms.
 - A balança não aguarda resposta do servidor, o pessoal que a implementou só quis resolver o problema sem muita preocupação. (Fire and forget)
 - Depois de descarregar, o caminhão pode receber uma nova demanda de transporte.
 - Cada tipo de grão possui um preço de compra por tonelada.
 - O preço de venda de cada tipo de grão é determinado aplicando uma margem de lucro, que deve variar entre 5% (mínima) e 20% (máxima) sobre o preço de compra.
 - A margem de lucro é inversamente proporcional à quantidade disponível de cada tipo de grão na doca: quanto mais escasso o grão, maior a margem aplicada. 

# Detalhes do protocolo de comunicação das balanças: 
 - Cada balança (identificada pelo seu id) utiliza um ESP32 que envia, a cada 100ms enquanto houver caminhão presente, uma requisição HTTP ao servidor no seguinte formato:

{
  "id": "<id da balança>",
  "plate": "<placa do caminhão>",
  "weight": <peso total>
}

# Observação: não é necessário implementar fisicamente a balança; para simular o ESP32, basta realizar chamadas HTTP ao endpoint responsável por receber os dados das pesagens.

# Especificações: Para este projeto, deverá ser utilizado:
 - Linguagem de programação: Go
 - Banco de dados: MySQL
   - O nome do database deve se chamar DESAFIOSERASA
   - A senha do usuário root a ser utilizada é: vieira

# Organização dos arquivos: a estrutura do projeto deve ser a seguinte:

 ___ cmd
|    |__ server
|    |  |__ main.go
|    |
|    |__ simulator
|       |__ main.go
|
|___ docs
|    |__ ARCHITECTURE.md
|    |__ REPORTS.md
|    |__ STABILIZATION.md
|
|___ internal
|    |__ config
|        |__ config.go
|    |__ domain
|        |__ entities.go
|    |__ handler
|        |__ cadastro.go
|        |__ handler.go
|    |__ middleware
|        |__ auth.go
|    |__ repository
|        |__ repository.go
|        |__ mySQL.go
|    |__ seed
|        |__ seed.go
|    |__ service
|        |__ pricing_test.go
|        |__ pricing.go
|        |__ reports.go
|        |__ weighing.go
|    |__ stabilization
|        |__ detector_test.go
|        |__ detector.go