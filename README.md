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

No n8n, quase tudo é uma string grande onde podes misturar texto e variáveis. No Autoyetu, nós temos 3 tipos de campos distintos, e a regra deve adaptar-se a cada um:

Campos de Texto Livre (URLs, Mensagens, JSON Body):
Regra: Obrigatório usar {{ }}. O que estiver fora das chaves é literal.
Exemplo: https://api.com/users/{{ items[0].id }}
Estado: Já funciona assim perfeitamente.
Campos de Path (Array Path, Sort Field):
Regra: NÃO se usa {{ }}. Espera-se apenas o caminho cru (JSONPath).
Exemplo: items.0.age ou myApi.data.users
Estado: Já funciona assim.
Campos de Condição Lógica (IF Expression, Switch Value, Filter Condition):
O Problema: Aqui mora o perigo. Se obrigar o usuário a escrever {{ items[0].age }} == 25, o nosso template.Render vai resolver a variável para "25" (string), e a comparação "25" == 25 falha no expr-lang! O bug de tipagem que corrigimos anteriormente voltava!
A Melhor Solução: Dar liberdade total ao usuário. Se ele escrever {{ items[0].age }} == 25, nós removemos as chaves silenciosamente e passamos a expressão pura (items[0].age == 25) para o expr-lang avaliar contra o contexto nativo.

persistNodeIO continua incondicional — grava IO completo de todo nó, em toda execução, mesmo indo para o buffer assíncrono agora (o que já reduz bastante a pressão de escrita). Se o volume de NodeIOData continuar a crescer rápido, ainda vale tornar isso opt-in por execução (save_io flag), mas isto é otimização, não bug — pode esperar.

###########################################################################

Agora vamos falar sobre arquivos. Para arquivos pequenos, como pdfs e documentos textuais pequenos podemos usar In-Memory Context.
Arquivos Gigantes (exemplo +100MB / Vídeos): podemos implementar um armazenamento de blobs temporário em disco e s3 ou outro(Pattern Adapter com o defaut sendo o proprio disco do servidor) (similar à chave $binary do n8n) para que arquivos gigantescos não sobrecarreguem a memória do Redis durante o trânsito do workflow. Faça um plano de implementação.

Quero que arquivos sejam cidadãos de primeira classe no autoyetu.
