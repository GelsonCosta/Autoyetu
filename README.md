### PENDENTES

5. Circuit Breaker em memória
   Não vale a pena mudar agora. Como o revisor disse, isto só faz sentido se fores fazer scale out (múltiplas instâncias da API atrás de um Load Balancer). Como atualmente corres uma instância monolítica, ter o circuit breaker em memória atende perfeitamente. Quando passares para Kubernetes com múltiplos pods, aí sim, move-se o estado do circuit breaker para o Redis. Até lá, é otimização prematura.
