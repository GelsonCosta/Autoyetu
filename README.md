### PENDENTES

## ADICIONAR VERSIONAMENTO DE CUSTOM NODES E SOFT DELETE.

## ADICIONAR EDITOR DE NODES DO ADMINISTRADOR

Circuit Breaker em memória
Não vale a pena mudar agora. Como o revisor disse, isto só faz sentido se fores fazer scale out (múltiplas instâncias da API atrás de um Load Balancer). Como atualmente corres uma instância monolítica, ter o circuit breaker em memória atende perfeitamente. Quando passares para Kubernetes com múltiplos pods, aí sim, move-se o estado do circuit breaker para o Redis. Até lá, é otimização prematura.

Correção Completa Do Motor de Expressões
Modelo de Categorização Do n8n (Front e Backend) Exclusiva para nodes Nativos e Pesquisa de Nodes
Adicionar Conjunto de Nodes Core e Top Nodes Nativos
Modelo de Categorização Do n8n para Custom Nodes e Nodes da Comunidade
Aperfeiçoamento do Node Maker (Adiciona custom nodes) - Colocar Intelissense
Node Maker do Admin (Baseado no Node Maker normal - Adiciona tipos de nodes oficiais)
Garantir que Custom Nodes devem ser SoftDeleted e Versionaveis (Para evitar erros futuros)

https://chat.z.ai/c/d7e81964-a03c-490d-9652-50808c4594e4
