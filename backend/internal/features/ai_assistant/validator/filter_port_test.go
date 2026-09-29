package validator

import "testing"

// O FILTER tinha duas portas, "kept" e "discarded", e o handle é texto livre no schema — não um
// enum. Um modelo que ainda escreva esse vocabulário (ou "true"/"false", da altura em que o nó se
// comportava como um IF quando não havia array) gravava a ligação numa porta que o canvas já não
// desenha, e o ramo deixava de correr sem nada a apontar o motivo.
func TestHealFilterHandleFoldsLegacyPortsIntoMain(t *testing.T) {
	cases := []struct {
		handle string
		want   string
		why    string
	}{
		{"main", "main", "a porta real fica como está"},
		{"", "main", "sem ramo indicado é main, como em qualquer nó"},
		{"kept", "main", "a porta antiga dos aprovados dobra-se em main"},
		{"discarded", "main", "a porta antiga dos reprovados dobra-se em main"},
		{"KEPT", "main", "a comparação não distingue maiúsculas"},
		{"true", "main", "o vocabulário booleano do IF não existe no FILTER"},
		{"false", "main", "nem o falso"},
		{"error", "error", "a porta de erro é real no motor e não pode ser absorvida"},
	}

	for _, tc := range cases {
		t.Run(tc.handle, func(t *testing.T) {
			if got := healSourceHandle("FILTER", tc.handle); got != tc.want {
				t.Fatalf("healSourceHandle(FILTER, %q) = %q, queria %q — %s", tc.handle, got, tc.want, tc.why)
			}
		})
	}
}

// O healing é por tipo de nó: um IF continua a curar para true/false.
func TestHealFilterHandleLeavesOtherNodesAlone(t *testing.T) {
	if got := healSourceHandle("IF", "kept"); got != "true" {
		t.Fatalf("o IF devia curar para true, obteve %q", got)
	}
	if got := healSourceHandle("CODE", "kept"); got != "kept" {
		t.Fatalf("um nó que não é FILTER devia ficar intacto, obteve %q", got)
	}
}
