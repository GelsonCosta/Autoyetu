/**
 * Evaluates template expressions like `{{ $json.user.name }}` against the node's inputData
 * in real-time on the client side, giving instant n8n-like preview feedback.
 */

export function resolvePath(obj: any, path: string): any {
  if (obj === null || obj === undefined || !path) return undefined;

  // Limpa prefixos comuns como $json, items, self
  let clean = path.trim();
  clean = clean.replace(/^\$json\./, "");
  clean = clean.replace(/^\$context\./, "");
  clean = clean.replace(/^items\./, "");
  clean = clean.replace(/\[(\d+)\]/g, ".$1"); // converte [0] em .0

  // Se for apenas "$json", retorna o objeto inteiro
  if (clean === "$json" || clean === "") return obj;

  const parts = clean.split(".");
  let current: any = obj;

  for (const part of parts) {
    if (current === null || current === undefined) return undefined;

    if (Array.isArray(current)) {
      const idx = Number(part);
      if (!isNaN(idx) && idx >= 0 && idx < current.length) {
        current = current[idx];
      } else if (current.length > 0 && typeof current[0] === "object") {
        // Se o usuário omitiu o índice 0, tenta acessar o primeiro item (como o n8n faz)
        current = current[0]?.[part];
      } else {
        return undefined;
      }
    } else if (typeof current === "object") {
      current = current[part];
    } else {
      return undefined;
    }
  }

  return current;
}

export interface PreviewResult {
  evaluatedValue: any;
  displayText: string;
  isExpression: boolean;
  hasError: boolean;
  type: string;
  warning?: string;
}

export function evaluateLivePreview(
  text: any,
  inputData: any
): PreviewResult | null {
  if (text === null || text === undefined || text === "") {
    return null;
  }

  const str = String(text);

  // Se não contém delimitadores de expressão, não precisa de prévia especial
  if (!str.includes("{{")) {
    return null;
  }

  const exprRegex = /\{\{\s*([^}]+)\s*\}\}/g;
  const matches = [...str.matchAll(exprRegex)];

  if (matches.length === 0) {
    return null;
  }

  // Caso especial: o campo inteiro é apenas UMA expressão (ex: `{{ $json.total }}`)
  // Preserva o tipo primitivo nativo (número, booleano, array, etc.)
  if (matches.length === 1 && matches[0][0].trim() === str.trim()) {
    const exprContent = matches[0][1].trim();

    // Helpers nativos
    if (exprContent === "$now") {
      const nowIso = new Date().toISOString();
      return {
        evaluatedValue: nowIso,
        displayText: nowIso,
        isExpression: true,
        hasError: false,
        type: "string",
      };
    }
    if (exprContent === "$today") {
      const today = new Date().toISOString().split("T")[0];
      return {
        evaluatedValue: today,
        displayText: today,
        isExpression: true,
        hasError: false,
        type: "string",
      };
    }

    const val = resolvePath(inputData, exprContent);
    if (val === undefined) {
      return {
        evaluatedValue: undefined,
        displayText: "(indefinido)",
        isExpression: true,
        hasError: true,
        type: "undefined",
        warning: `Campo '${exprContent.replace(/^\$json\./, "")}' não encontrado no nó anterior`,
      };
    }

    const valType = Array.isArray(val) ? "array" : typeof val;
    let display = "";
    if (typeof val === "object" && val !== null) {
      display = JSON.stringify(val);
    } else {
      display = String(val);
    }

    return {
      evaluatedValue: val,
      displayText: display,
      isExpression: true,
      hasError: false,
      type: valType,
    };
  }

  // Interpolação de múltiplas expressões em string (ex: "Olá {{ $json.nome }}, seu saldo é {{ $json.saldo }}")
  let hasMissingField = false;
  let missingFieldName = "";

  const interpolated = str.replace(exprRegex, (_, exprContent) => {
    const trimmed = exprContent.trim();
    if (trimmed === "$now") return new Date().toISOString();
    if (trimmed === "$today") return new Date().toISOString().split("T")[0];

    const val = resolvePath(inputData, trimmed);
    if (val === undefined) {
      hasMissingField = true;
      missingFieldName = trimmed.replace(/^\$json\./, "");
      return `[não encontrado: ${missingFieldName}]`;
    }

    if (typeof val === "object" && val !== null) {
      return JSON.stringify(val);
    }
    return String(val);
  });

  return {
    evaluatedValue: interpolated,
    displayText: interpolated,
    isExpression: true,
    hasError: hasMissingField,
    type: "string",
    warning: hasMissingField
      ? `Campo '${missingFieldName}' não encontrado no nó anterior`
      : undefined,
  };
}

export interface IfEvaluationResult {
  result: boolean | null; // true, false, or null if cannot evaluate
  reason: string;
  details?: { field: string; expected: any; actual: any; passed: boolean }[];
}

export function evaluateIfCondition(
  values: Record<string, any>,
  inputData: any
): IfEvaluationResult {
  if (!inputData || (typeof inputData === "object" && Object.keys(inputData).length === 0)) {
    return {
      result: null,
      reason: "Aguardando dados de entrada para testar condição.",
    };
  }

  const mode = values?.mode || "expression";

  if (mode === "rules") {
    const rules = values?.rules;
    if (!rules || !Array.isArray(rules) || rules.length === 0) {
      return {
        result: null,
        reason: "Nenhuma regra definida ainda.",
      };
    }

    const details: { field: string; expected: any; actual: any; passed: boolean }[] = [];
    let allPassed = true;

    for (const rule of rules) {
      if (!rule || !rule.field) continue;
      const actualVal = resolvePath(inputData, rule.field);
      const actualStr = actualVal !== undefined && actualVal !== null ? String(actualVal) : "";

      // Interpolate comparison value if it has {{ ... }}
      const expectedPreview = evaluateLivePreview(rule.value, inputData);
      const expectedStr = expectedPreview ? String(expectedPreview.evaluatedValue) : String(rule.value ?? "");

      const op = rule.operator || "eq";
      let passed = false;

      const numA = Number(actualStr);
      const numB = Number(expectedStr);
      const isNum = !isNaN(numA) && !isNaN(numB) && actualStr !== "" && expectedStr !== "";

      switch (op) {
        case "eq":
        case "equals":
          passed = isNum ? numA === numB : actualStr === expectedStr;
          break;
        case "ne":
        case "notEquals":
          passed = isNum ? numA !== numB : actualStr !== expectedStr;
          break;
        case "contains":
          passed = actualStr.toLowerCase().includes(expectedStr.toLowerCase());
          break;
        case "notContains":
          passed = !actualStr.toLowerCase().includes(expectedStr.toLowerCase());
          break;
        case "startsWith":
          passed = actualStr.startsWith(expectedStr);
          break;
        case "endsWith":
          passed = actualStr.endsWith(expectedStr);
          break;
        case "isEmpty":
          passed = actualVal === "" || actualVal === null || actualVal === undefined;
          break;
        case "isNotEmpty":
          passed = actualVal !== "" && actualVal !== null && actualVal !== undefined;
          break;
        case "gt":
          passed = isNum ? numA > numB : actualStr > expectedStr;
          break;
        case "lt":
          passed = isNum ? numA < numB : actualStr < expectedStr;
          break;
        case "gte":
          passed = isNum ? numA >= numB : actualStr >= expectedStr;
          break;
        case "lte":
          passed = isNum ? numA <= numB : actualStr <= expectedStr;
          break;
        default:
          passed = actualStr === expectedStr;
      }

      details.push({
        field: rule.field,
        expected: expectedStr,
        actual: actualStr,
        passed,
      });

      if (!passed) {
        allPassed = false;
      }
    }

    if (details.length === 0) {
      return {
        result: null,
        reason: "Preencha o campo da regra.",
      };
    }

    return {
      result: allPassed,
      reason: allPassed
        ? `Todas as ${details.length} regra(s) foram satisfeitas.`
        : `${details.filter((d) => !d.passed).length} de ${details.length} regra(s) não foram atendidas.`,
      details,
    };
  }

  // Expression mode
  const condition = values?.condition !== undefined ? String(values.condition).trim() : "";
  if (!condition) {
    return {
      result: null,
      reason: "Defina uma expressão para testar.",
    };
  }

  try {
    let clean = condition;
    // Remove backticks if wrapped
    if (clean.startsWith("`") && clean.endsWith("`") && clean.length >= 2) {
      clean = clean.slice(1, -1);
    }
    // Convert {{ $json.foo }} to ($json.foo)
    clean = clean.replace(/\{\{\s*([^}]+)\s*\}\}/g, "($1)");
    clean = clean.replace(/\band\b/gi, "&&").replace(/\bor\b/gi, "||").replace(/\bnot\b/gi, "!");

    const context = {
      $json: inputData,
      $context: inputData,
      items: Array.isArray(inputData) ? inputData : [inputData],
      item: Array.isArray(inputData) && inputData.length > 0 ? inputData[0] : inputData,
    };

    const fn = new Function(
      "$json",
      "$context",
      "items",
      "item",
      `try { return Boolean(${clean}); } catch(e) { return null; }`
    );
    const evalRes = fn(context.$json, context.$context, context.items, context.item);

    if (evalRes === null) {
      return {
        result: null,
        reason: "Não foi possível avaliar a expressão com os dados atuais.",
      };
    }

    return {
      result: evalRes,
      reason: evalRes
        ? "Expressão avaliada como Verdadeira (True)."
        : "Expressão avaliada como Falsa (False).",
    };
  } catch (err: any) {
    return {
      result: null,
      reason: `Sintaxe da expressão: ${err.message}`,
    };
  }
}

