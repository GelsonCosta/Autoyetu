import type { NodeProperty } from "@/features/editor/types/node-descriptor.types";

/**
 * What the node's code reads from what the node's form declares.
 *
 * A custom node is two artefacts that have to agree: the descriptor says which fields the form
 * shows, and the code reads them back out of `$params`. Nothing checked that they matched, so
 * renaming a field or mistyping one in the code produced a node that renders fine, saves fine, and
 * then quietly reads `undefined` at run time.
 *
 * This is a lint, not a parser: it reads the source as text. It is deliberately generous about what
 * counts as a read (a false "unused" is noise) and strict about what counts as declared.
 */
export interface DescriptorCodeIssue {
  kind: "unknown-param" | "unused-param" | "credential-unbound";
  name: string;
  message: string;
}

/** Property names the form treats as plumbing rather than as the node's own business. */
const PLUMBING_PROPERTIES = new Set(["variableName", "credentialId"]);

export function checkDescriptorAgainstCode(
  properties: NodeProperty[] | undefined,
  code: string | undefined,
): DescriptorCodeIssue[] {
  const declared = (properties ?? []).map((p) => p.name).filter(Boolean);
  const declaredSet = new Set(declared);
  const source = code ?? "";

  if (!source.trim()) return [];

  const issues: DescriptorCodeIssue[] = [];
  const reads = collectParamReads(source);

  for (const name of reads.names) {
    if (!declaredSet.has(name)) {
      issues.push({
        kind: "unknown-param",
        name,
        message: `O código lê "$params.${name}" mas o descriptor não declara esse campo — vai chegar undefined.`,
      });
    }
  }

  // Only meaningful when the reads are enumerable. Spreading or enumerating `$params` reads
  // everything, so "declared but unread" would be wrong.
  if (!reads.readsEverything) {
    for (const name of declared) {
      if (PLUMBING_PROPERTIES.has(name)) continue;
      if (reads.names.has(name)) continue;
      issues.push({
        kind: "unused-param",
        name,
        message: `O descriptor declara "${name}" mas o código nunca o lê.`,
      });
    }
  }

  // Evidence, not a guess: the code reaches for a credential, so it needs one declared. Offering
  // this only when the code asks for it keeps nodes that need no credential free of the field.
  const usesCredentials = /\$credentials\b/.test(source);
  const declaresCredential = (properties ?? []).some(
    (p) => p.type === "credential" || p.name.toLowerCase().includes("credential"),
  );
  if (usesCredentials && !declaresCredential) {
    issues.push({
      kind: "credential-unbound",
      name: "credentialId",
      message:
        "O código usa $credentials mas o nó não tem um campo de credencial — sem ele, $credentials chega vazio.",
    });
  }

  return issues;
}

interface ParamReads {
  names: Set<string>;
  /** True when the code reads `$params` wholesale, so every declared field is used. */
  readsEverything: boolean;
}

const MEMBER_ACCESS = /\$params\s*(?:\?\.|\.)\s*([A-Za-z_$][\w$]*)/g;
const INDEX_ACCESS = /\$params\s*\[\s*['"]([^'"]+)['"]\s*\]/g;
const DESTRUCTURE = /\{([^{}]*)\}\s*=\s*\$params\b/g;
/** A bare `$params` reference, e.g. `JSON.stringify($params)` or `...$params`. */
const BARE_REFERENCE = /\$params\b(?!\s*(?:\?\.|\.)\s*[A-Za-z_$])(?!\s*\[)/;

export function collectParamReads(source: string): ParamReads {
  const names = new Set<string>();
  let readsEverything = false;

  for (const match of source.matchAll(MEMBER_ACCESS)) names.add(match[1]);
  for (const match of source.matchAll(INDEX_ACCESS)) names.add(match[1]);

  // Destructuring is removed before looking for a bare `$params`: `const { a } = $params;` ends in
  // `$params` too, and counting that as a wholesale read would switch off the unused check for
  // exactly the shape this helper generates.
  let remaining = source;
  for (const match of source.matchAll(DESTRUCTURE)) {
    if (match[1].includes("...")) {
      readsEverything = true;
    } else {
      for (const name of destructuredKeys(match[1])) names.add(name);
    }
    remaining = remaining.replace(match[0], " ");
  }

  // Whatever is left mentioning `$params` without reading a field off it — an alias, a spread, a
  // `JSON.stringify($params)` — uses every declared field.
  if (BARE_REFERENCE.test(remaining)) readsEverything = true;

  return { names, readsEverything };
}

/** Keys of a destructuring pattern body, e.g. `a, b: c = 1, "d-e": f` → a, b, d-e. */
function destructuredKeys(body: string): string[] {
  const keys: string[] = [];
  let depth = 0;
  let current = "";

  const flush = () => {
    const part = current.trim();
    current = "";
    if (!part) return;
    // Only the key half matters: `{ key: localName }` binds `key`.
    const key = part.split(":")[0].split("=")[0].trim();
    const unquoted = key.replace(/^['"]|['"]$/g, "");
    if (unquoted) keys.push(unquoted);
  };

  for (const char of body) {
    if (char === "{" || char === "[") depth++;
    if (char === "}" || char === "]") depth--;
    if (char === "," && depth === 0) {
      flush();
      continue;
    }
    current += char;
  }
  flush();

  return keys;
}

/**
 * The reads, as a starter snippet for the code editor.
 *
 * Names that are not valid JavaScript identifiers cannot be destructured directly, so they are
 * read by index — the same shape the checker recognises on the way back.
 */
export function buildParamReadSnippet(properties: NodeProperty[] | undefined): string {
  const names = (properties ?? [])
    .map((p) => p.name)
    .filter((name) => name && !PLUMBING_PROPERTIES.has(name));

  if (names.length === 0) return "";

  const simple = names.filter((name) => /^[A-Za-z_$][\w$]*$/.test(name));
  const awkward = names.filter((name) => !/^[A-Za-z_$][\w$]*$/.test(name));

  const lines: string[] = [];
  if (simple.length > 0) lines.push(`const { ${simple.join(", ")} } = $params;`);
  for (const name of awkward) {
    lines.push(`const ${toIdentifier(name)} = $params[${JSON.stringify(name)}];`);
  }

  return lines.join("\n");
}

/** `valor-total` → `valorTotal`, so an awkward field still gets a usable local name. */
export function toIdentifier(name: string): string {
  const camel = name
    .split(/[^A-Za-z0-9]+/)
    .filter(Boolean)
    .map((part, index) =>
      index === 0 ? part : part.charAt(0).toUpperCase() + part.slice(1),
    )
    .join("");
  return /^[A-Za-z_$]/.test(camel) ? camel : `field${camel}`;
}
