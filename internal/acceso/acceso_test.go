package acceso

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

func TestHashYVerificacionDeClave(t *testing.T) {
	hash, err := HashClave("Correcta-Caballo-2026")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("formato inesperado: %s", hash)
	}
	if strings.Contains(hash, "Correcta") {
		t.Fatal("el hash contiene la contraseña")
	}
	if !VerificarClave("Correcta-Caballo-2026", hash) {
		t.Fatal("la contraseña correcta debe verificar")
	}
	otro, _ := HashClave("Correcta-Caballo-2026")
	if otro == hash {
		t.Fatal("dos hashes de la misma contraseña deben diferir (sal aleatoria)")
	}
	for nombre, intento := range map[string]string{
		"otra clave": "correcta-caballo-2026", "vacía": "", "gigante": strings.Repeat("a", LargoMaximoClave+1),
	} {
		if VerificarClave(intento, hash) {
			t.Errorf("%s: no debe verificar", nombre)
		}
	}
}

func TestVerificarClaveRechazaHashesInvalidos(t *testing.T) {
	for _, hash := range []string{
		"", "texto-plano", "$2a$10$bcryptnoaceptado",
		"$argon2id$v=19$m=19456,t=2,p=1$%%%$%%%",
		"$argon2id$v=18$m=19456,t=2,p=1$c2Fs$bGxhdmU",
		"$argon2id$v=19$m=999999999,t=2,p=1$c2Fsc2Fsc2Fs$bGxhdmVsbGF2ZQ", // memoria desmedida
		"$argon2id$v=19$m=19456,t=999,p=1$c2Fsc2Fsc2Fs$bGxhdmVsbGF2ZQ",   // pasadas desmedidas
		"$argon2id$v=19$m=19456,t=2,p=0$c2Fsc2Fsc2Fs$bGxhdmVsbGF2ZQ",
	} {
		if VerificarClave("cualquiera", hash) {
			t.Errorf("el hash %q no debe verificar", hash)
		}
	}
}

func TestValidarClaveSegunPolitica(t *testing.T) {
	estricta := tenants.Seguridad{ClaveLongitudMinima: 12, ClaveRequiereMayuscula: true, ClaveRequiereNumero: true, ClaveRequiereSimbolo: true}
	casos := []struct{ clave, codigo string }{
		{"Corta-1", "CLAVE_MUY_CORTA"},
		{"sin-mayuscula-123", "CLAVE_SIN_MAYUSCULA"},
		{"Sin-Numero-Alguno", "CLAVE_SIN_NUMERO"},
		{"SinSimbolo12345", "CLAVE_SIN_SIMBOLO"},
		{strings.Repeat("Aa1-", 40), "CLAVE_MUY_LARGA"},
		{"Válida-Con-Ñ-2026", ""},
	}
	for _, caso := range casos {
		err := ValidarClave(caso.clave, estricta)
		codigo, _ := bd.CodigoNegocio(err)
		if codigo != caso.codigo {
			t.Errorf("%q: código %q, se esperaba %q", caso.clave, codigo, caso.codigo)
		}
	}
	if err := ValidarClave("solo minusculas largas", tenants.Seguridad{ClaveLongitudMinima: 12}); err != nil {
		t.Errorf("una política sin exigencias solo mira el largo: %v", err)
	}
}

func TestCodigosDeAcceso(t *testing.T) {
	formato := regexp.MustCompile(`^[A-HJ-NP-Z2-9]{4}(-[A-HJ-NP-Z2-9]{4}){3}$`)
	vistos := map[string]bool{}
	for range 200 {
		texto, hash := NuevoCodigo()
		if !formato.MatchString(texto) {
			t.Fatalf("formato inesperado: %s", texto)
		}
		if len(hash) != 64 || hash != HashCodigo(texto) {
			t.Fatalf("hash inconsistente para %s", texto)
		}
		if vistos[texto] {
			t.Fatalf("código repetido: %s", texto)
		}
		vistos[texto] = true
	}
	if HashCodigo(" abcd-efgh jkmn-pqrs ") != HashCodigo("ABCDEFGHJKMNPQRS") {
		t.Fatal("el código debe aceptarse sin importar mayúsculas, guiones ni espacios")
	}
}

func TestIdentificadoresDeSesion(t *testing.T) {
	id, hash := NuevaSesion()
	otro, _ := NuevaSesion()
	if len(id) != 43 || id == otro {
		t.Fatalf("identificadores inesperados: %q, %q", id, otro)
	}
	if hash != HashSesion(id) || len(hash) != 64 || strings.Contains(hash, id) {
		t.Fatal("el hash de sesión no corresponde")
	}
}

func TestPasoTOTP(t *testing.T) {
	secreto, err := NuevoSecretoTOTP("Acme", "ana@acme.test")
	if err != nil {
		t.Fatal(err)
	}
	ahora := time.Unix(1_800_000_015, 0)
	paso := uint64(ahora.Unix() / 30)
	codigo := func(momento time.Time) string {
		c, err := totp.GenerateCode(secreto, momento)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	if obtenido, ok := PasoTOTP(secreto, codigo(ahora), ahora); !ok || obtenido != paso {
		t.Fatalf("código actual: paso %d, ok %v", obtenido, ok)
	}
	if obtenido, ok := PasoTOTP(secreto, " "+codigo(ahora.Add(-30*time.Second))+" ", ahora); !ok || obtenido != paso-1 {
		t.Fatalf("código del intervalo anterior: paso %d, ok %v", obtenido, ok)
	}
	if obtenido, ok := PasoTOTP(secreto, codigo(ahora.Add(30*time.Second)), ahora); !ok || obtenido != paso+1 {
		t.Fatalf("código del intervalo siguiente: paso %d, ok %v", obtenido, ok)
	}
	for nombre, intento := range map[string]string{
		"viejo": codigo(ahora.Add(-90 * time.Second)), "futuro": codigo(ahora.Add(90 * time.Second)),
		"vacío": "", "corto": "12345", "letras": "abcdef",
	} {
		if _, ok := PasoTOTP(secreto, intento, ahora); ok {
			t.Errorf("%s: no debe aceptarse", nombre)
		}
	}
	otroSecreto, _ := NuevoSecretoTOTP("Acme", "luis@acme.test")
	if _, ok := PasoTOTP(otroSecreto, codigo(ahora), ahora); ok {
		t.Fatal("el código de otro usuario no debe aceptarse")
	}
}

func TestQRDeTOTP(t *testing.T) {
	imagen, err := QRDeTOTP("Acme & Hijos", "ana@acme.test", "JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(imagen), "\x89PNG") {
		t.Fatal("el QR debe ser un PNG")
	}
}

func TestEstadosDeSesion(t *testing.T) {
	casos := []struct {
		sesion                   Sesion
		faltaCodigo, faltaConfig bool
	}{
		{Sesion{}, false, false},
		{Sesion{MFAActivo: true}, true, false},
		{Sesion{MFAActivo: true, MFAVerificado: true}, false, false},
		{Sesion{MFAObligatorio: true}, false, true},
		{Sesion{MFAObligatorio: true, MFAActivo: true}, true, false},
		{Sesion{MFAObligatorio: true, MFAActivo: true, MFAVerificado: true}, false, false},
	}
	for _, caso := range casos {
		s := caso.sesion
		if s.FaltaCodigoMFA() != caso.faltaCodigo || s.FaltaConfigurarMFA() != caso.faltaConfig ||
			s.Completa() != (!caso.faltaCodigo && !caso.faltaConfig) {
			t.Errorf("%+v: estados inesperados", s)
		}
	}
}
