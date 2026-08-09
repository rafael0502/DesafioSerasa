# Tarefas: 

- [ ] Implementar as rotinas de cadastros para armazenar:
  - [ ] Caminhão
  - [ ] Tipo de grão
  - [ ] Filial
  - [ ] Balança
  - [ ] Transação de transporte: é a transação de compra e pesagem de grãos de um tipo para um caminhão, início e fim.

- [ ] Implementar um endpoint HTTP capaz de receber as requisições do ESP32 conforme o JSON (plate, weight) descrito no arquivo global.md. Considere que todas as balanças podem enviar dados simultaneamente.

- [ ] Persistir com estabilização
  - [ ] Salve os dados de pesagem apenas quando o peso estiver estabilizado. 
  - [ ] Elabore e descreva uma estratégia para identificar automaticamente o momento em que a balança está estabilizada.
  - [ ] Armazene:
    - [ ] Placa
    - [ ] Peso bruto estabilizado
    - [ ] Tara (do cadastro)
    - [ ] Peso líquido (resultado do cálculo Peso bruto - Tara)
    - [ ] Data e hora da pesagem
    - [ ] Id da balança
    - [ ] Tipo de grão
    - [ ] Custo da carga

- [ ] Relatórios/Estatíticas
  - [ ] Valide quais dados serão informações são importantes para análise administrativa.
  - [ ] Crie ou Desenhe relatórios com as informações que você acha importante.

- [ ] Extras
  - [ ] Crie uma rotina que valide se a autenticação das balanças é de uma balança autorizada.
  - [ ] Retentativa e idempotência nas requisições da balança.
  - [ ] Sugira como expandir e melhorar tudo que foi listado anteriormente.

- [ ] Testes
  - [ ] Crie rotinas de testes automatizados para todas as funcionalidades implementadas.

- [ ] Documentação
  - [ ] Crie a documentação da arquitetura
  - [ ] Crie a documentação dos reports
  - [ ] Crie a documentação da estabilização