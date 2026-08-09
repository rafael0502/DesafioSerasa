# Arquitetura do DesafioSerasa

O sistema foi organizado seguindo uma arquitetura simples em camadas para garantir separação de responsabilidades e escalabilidade.

- `cmd/server/main.go`: inicializa o servidor HTTP e integra configuração, repositório, serviços, detector de estabilização e rotas.
- `internal/config/config.go`: carrega a configuração de conexão com MySQL e a porta HTTP.
- `internal/domain/entities.go`: define entidades como caminhão, grão, filial, balança, transação e pesagem.
- `internal/repository`: implementa o acesso a MySQL e garante a criação das tabelas do banco.
- `internal/handler`: contém os endpoints de cadastro, criação de transações, recepção de medições e relatórios.
- `internal/middleware/auth.go`: valida se a requisição da balança possui token de autenticação autorizado.
- `internal/service`: encapsula regras de negócio, como cálculo de custo e margem de lucro.
- `internal/stabilization`: detecta quando a balança está estabilizada antes de persistir a pesagem.
- `cmd/simulator/main.go`: simula um ESP32 enviando leituras periódicas para o servidor.
