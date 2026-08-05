package sandbox

import (
	"strconv"
	"strings"
)

// buildJSWrapper cria o código JS que envolve o código do usuário.
func buildJSWrapper(userCode, inputJSON, contextJSON string, opts ExecOptions) string {
	// 1. Escapa as strings JSON para podermos embutir com segurança no JS
	escapedInputJSON := jsEscape(inputJSON)
	escapedContextJSON := jsEscape(contextJSON)

	// 2. Bloqueio básico de palavras perigosas (defesa em profundidade)
	blockList := []string{
		"import(",
		"require(",
		"process.",
		"globalThis.__",
	}
	for _, b := range blockList {
		if strings.Contains(userCode, b) {
			userCode = strings.ReplaceAll(userCode, b, "/*blocked:"+b+"*/")
		}
	}

	// 3. Escapa o código do usuário para ser injetado como string no new Function()
	escapedUserCode := jsEscape(userCode)

	// Calcula o tempo limite em milissegundos para injetar no JS
	timeoutMs := int(opts.Timeout.Milliseconds())

	// 4. Constrói o wrapper (Agora como async function para suportar await)
	return `(async function() {
        "use strict";
        
        // Envolve tudo num try/catch gigante para garantir que devolvemos sempre um JSON válido ao Go
        try {
            // ─── 1. Hidrata dados de entrada (via JSON para isolamento de protótipo) ───
            var __input = JSON.parse("` + escapedInputJSON + `");
            var __context = JSON.parse("` + escapedContextJSON + `");
            var __logs = [];
            var __error = null;

            // ─── 2. Captura de console.log ───
            var console = {
                log:   function() { __logs.push(__formatArgs(arguments)); },
                info:  function() { __logs.push(__formatArgs(arguments)); },
                warn:  function() { __logs.push("[WARN] " + __formatArgs(arguments)); },
                error: function() { __logs.push("[ERROR] " + __formatArgs(arguments)); }
            };
            function __formatArgs(args) {
                var parts = [];
                for (var i = 0; i < args.length; i++) {
                    try {
                        var a = args[i];
                        parts.push(typeof a === "object" ? JSON.stringify(a) : String(a));
                    } catch(e) { parts.push("[unserializable]"); }
                }
                return parts.join(" ");
            }

            // ─── 3. API $input (estilo n8n) ───
            var $input = {
                all:    function() { return __input; },
                first:  function() { return __input.length > 0 ? __input[0] : null; },
                last:   function() { return __input.length > 0 ? __input[__input.length-1] : null; },
                item:   __input.length > 0 ? __input[0] : null,
                length: __input.length
            };

            // ─── 4. Variáveis de Contexto ───
            var $context  = __context;
            var $workflow = { id: "` + opts.WorkflowID + `" };
            var $execution = { id: "` + opts.ExecutionID + `" };

            // ─── 5. API $http (Chama o node HTTP nativo do Autoyetu) ───
            var $http = {
                request: function(config) {
                    var reqJSON = JSON.stringify(config);
                    var raw = __goHTTPRequest(reqJSON);
                    if (!raw) {
                        throw new Error("HTTP request failed: no response from engine");
                    }
                    var resp = JSON.parse(raw);
                    if (resp.error) {
                        throw new Error("HTTP Engine Error: " + resp.error);
                    }
                    return resp;
                }
            };

            // ─── 6. Helpers ───
            var $now = function() { return new Date().toISOString(); };
            var $uuid = function() {
                return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
                    var r = Math.random() * 16 | 0, v = c === 'x' ? r : (r & 0x3 | 0x8);
                    return v.toString(16);
                });
            };

            // ─── 7. Executa o código do usuário isolado ───
            var __result;
            
            // CORREÇÃO: Timeout em JS para evitar que Promises infinitas segurem a thread C para sempre
            var __executionTimeoutMs = ` + strconv.Itoa(timeoutMs) + `;
            
            try {
                // Desempacota variáveis de contexto (ex: httpRequest1) para o scope da função
                var __contextKeys = [];
                var __contextValues = [];
                if (__context && typeof __context === "object") {
                    for (var __k in __context) {
                        if (Object.prototype.hasOwnProperty.call(__context, __k) && /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(__k)) {
                            __contextKeys.push(__k);
                            __contextValues.push(__context[__k]);
                        }
                    }
                }

                var __paramNames = ["$input", "$context", "$workflow", "$execution", "console", "$http", "$now", "$uuid"].concat(__contextKeys);
                var __paramValues = [$input, $context, $workflow, $execution, console, $http, $now, $uuid].concat(__contextValues);

                // Obter o construtor de AsyncFunction para permitir 'await' no código do utilizador
                var AsyncFunction = Object.getPrototypeOf(async function(){}).constructor;
                
                // Usar AsyncFunction em vez de Function
                var userFn = AsyncFunction.apply(null, __paramNames.concat(["` + escapedUserCode + `"]));
                
                // Criar uma Promise que rejeita ao fim do tempo limite
                var __timeoutPromise = new Promise(function(resolve, reject) {
                    setTimeout(function() {
                        reject(new Error("Code execution timed out after " + __executionTimeoutMs + "ms (Promise hang detected)"));
                    }, __executionTimeoutMs);
                });

                // Correr a função do utilizador contra a Promise de timeout
                __result = await Promise.race([
                    userFn.apply(null, __paramValues),
                    __timeoutPromise
                ]);
            } catch(e) {
                __error = (e && e.message) ? e.message : String(e);
                __result = null;
            }

            // ─── 8. Normaliza o resultado ───
            var output;
            if (__error) {
                output = [];
            } else if (Array.isArray(__result)) {
                output = __result.map(function(item) {
                    if (item && typeof item === "object" && item.json && typeof item.json === "object") {
                        return item.json; // Suporte ao formato { json: {...} } do n8n
                    }
                    return item;
                });
            } else if (__result && typeof __result === "object") {
                output = [__result];
            } else if (__result === null || __result === undefined) {
                output = []; // Sem return = passa input adiante (tratado no Go)
            } else {
                // Primitivos (string, number, bool) são envelopados
                output = [{ result: __result }];
            }

            // ─── 9. Retorna tudo como uma string JSON ───
            return JSON.stringify({ output: output, logs: __logs, error: __error });
            
        } catch(globalErr) {
            // Se algo catastrófico acontecer no wrapper, apanhamos e devolvemos um erro estruturado
            return JSON.stringify({ 
                output: [], 
                logs: [], 
                error: "Sandbox Wrapper Crash: " + (globalErr && globalErr.message ? globalErr.message : String(globalErr)) 
            });
        }
    })();`
}

// jsEscape escapa uma string para ser embutida em string JS com aspas duplas.
func jsEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}
