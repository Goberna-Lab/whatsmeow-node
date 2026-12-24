package main

import (
	"regexp"
	"testing"
)

// WhatsApp rechaza con 400 bad-request el pedido de código de vinculación si el nombre
// del dispositivo no viene como `Navegador (Sistema)` (ver la documentación de
// whatsmeow.Client.PairPhone). Con "Chrome" a secas pairCode no funcionó nunca.
func TestNombreDeVinculacionTieneNavegadorYSistema(t *testing.T) {
	if !regexp.MustCompile(`^[A-Za-z]+ \([A-Za-z ]+\)$`).MatchString(nombreDeVinculacion) {
		t.Fatalf("nombreDeVinculacion = %q; WhatsApp lo rechaza: tiene que ser «Navegador (Sistema)», por ejemplo «Chrome (Linux)»", nombreDeVinculacion)
	}
}
