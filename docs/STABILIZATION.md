# Documentação de Estabilização

## Estratégia de estabilização

A estabilização é feita por acumular amostras de peso em janelas móveis de medidas recebidas a cada 100ms.

Critérios:
- A cada amostra recebida, o detector armazena até 10 leituras mais recentes por balança+caminhão.
- Quando há pelo menos 5 leituras mais recentes, calcula-se o mínimo e o máximo.
- Se a diferença entre máximo e mínimo for menor que 2kg, a balança é considerada estabilizada.
- A média das 5 últimas leituras estabilizadas é usada como peso bruto final.

## Motivo

Este método evita gravar uma medição instável durante o aguardo de flexões e ruído no sinal do ESP32.
Isso permite registrar apenas leituras representativas de um caminhão parado sobre a balança.

## Expansões futuras

- usar desvio padrão em vez de apenas range de valores.
- validar o tempo mínimo de estabilidade (por exemplo 1s).
- diferenciar tare e peso bruto com múltiplos ciclos de carga.
