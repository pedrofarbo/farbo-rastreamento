package fiscal

import (
	"strings"
	"testing"
)

// O tomador da nota: com CPF vai sem endereço (a regra E0245 confere o
// município com o cadastro do CPF, e o nosso é o de entrega); com CNPJ leva o
// endereço; sem documento ou sem nome, a nota fica recusada até a central
// corrigir.
func TestTakerFor(t *testing.T) {
	address := &Address{Street: "Rua Augusta", Number: "500", District: "Consolação", City: "São Paulo", State: "SP", ZipCode: "01305000"}

	person, problem := takerFor(job{name: " Osvaldo ", email: "o@x.com", phone: "(11) 95555-0000", document: "529.982.247-25", address: address})
	if problem != "" || person.CPF != "52998224725" || person.CNPJ != "" || person.Name != "Osvaldo" ||
		person.Phone != "11955550000" || person.Address != nil {
		t.Errorf("pessoa física = %+v (%q)", person, problem)
	}

	company, problem := takerFor(job{name: "Associação", document: "11.222.333/0001-81", address: address})
	if problem != "" || company.CNPJ != "11222333000181" || company.CPF != "" || company.Address != address {
		t.Errorf("pessoa jurídica = %+v (%q)", company, problem)
	}

	if _, problem := takerFor(job{name: "Sem documento", document: "123"}); !strings.Contains(problem, "sem CPF ou CNPJ") {
		t.Errorf("sem documento = %q", problem)
	}
	if _, problem := takerFor(job{name: "  ", document: "52998224725"}); !strings.Contains(problem, "sem nome") {
		t.Errorf("sem nome = %q", problem)
	}
}
