// Package llaves administra la llave con la que la plataforma firma sus tokens y emite
// los tokens de servicio de vida corta. La firma la hace go-jose; aquí no se implementa
// criptografía propia.
package llaves

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/bd"
	"github.com/cabonifaz/baulapps/internal/cifrado"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

const (
	algoritmo = "RS256"
	bitsRSA   = 2048
	// VidaTokenDeServicio es lo que dura un token de servicio: alcanza para una consulta.
	VidaTokenDeServicio = 60 * time.Second
	// vigenciaEnMemoria es cada cuánto se vuelve a leer la llave activa de la base.
	vigenciaEnMemoria = 5 * time.Minute
	// UsoAcceso identifica el token con el que Baúl pregunta a una app por el acceso de una persona.
	UsoAcceso = "acceso"
)

// Consulta son los datos que viajan en un token de servicio.
type Consulta struct {
	Audiencia    string // client_id de la app que recibe el token
	UsuarioID    int64
	Correo       string
	Nombre       string
	TenantID     int64
	TenantCodigo string
	Prueba       bool // la consulta viene del botón "Probar conexión"
}

type reclamosDeServicio struct {
	Correo       string `json:"email"`
	Nombre       string `json:"name"`
	TenantID     int64  `json:"tenant_id"`
	TenantCodigo string `json:"tenant_codigo"`
	Uso          string `json:"uso"`
	Prueba       bool   `json:"prueba,omitempty"`
}

// Firmante firma tokens con la llave activa, que crea la primera vez que hace falta.
type Firmante struct {
	db     *sql.DB
	caja   *cifrado.Caja
	emisor string

	mu       sync.Mutex
	firmador jose.Signer
	leida    time.Time
}

// NuevoFirmante crea el firmante. emisor es la dirección pública de la plataforma (claim iss).
func NuevoFirmante(db *sql.DB, caja *cifrado.Caja, emisor string) *Firmante {
	return &Firmante{db: db, caja: caja, emisor: emisor}
}

// Emisor devuelve el valor del claim iss.
func (f *Firmante) Emisor() string { return f.emisor }

// TokenDeServicio emite un token firmado, válido un minuto y solo para la app indicada.
func (f *Firmante) TokenDeServicio(ctx context.Context, c Consulta) (string, error) {
	firmador, err := f.firmadorVigente(ctx)
	if err != nil {
		return "", err
	}
	ahora := time.Now()
	comunes := jwt.Claims{
		Issuer:   f.emisor,
		Subject:  strconv.FormatInt(c.UsuarioID, 10),
		Audience: jwt.Audience{c.Audiencia},
		IssuedAt: jwt.NewNumericDate(ahora),
		Expiry:   jwt.NewNumericDate(ahora.Add(VidaTokenDeServicio)),
		ID:       identificadorAleatorio(),
	}
	propios := reclamosDeServicio{
		Correo: c.Correo, Nombre: c.Nombre, TenantID: c.TenantID, TenantCodigo: c.TenantCodigo,
		Uso: UsoAcceso, Prueba: c.Prueba,
	}
	token, err := jwt.Signed(firmador).Claims(comunes).Claims(propios).Serialize()
	if err != nil {
		return "", fmt.Errorf("firmar token de servicio: %w", err)
	}
	return token, nil
}

// JWKS devuelve las llaves públicas con las que las apps verifican los tokens.
func (f *Firmante) JWKS(ctx context.Context) ([]byte, error) {
	if _, err := f.firmadorVigente(ctx); err != nil {
		return nil, err
	}
	conjunto := jose.JSONWebKeySet{Keys: []jose.JSONWebKey{}}
	err := bd.Filas(ctx, f.db, "CALL sp_llave_firma_publicas(?)", []any{tenants.IDPlataforma},
		func(filas *sql.Rows) error {
			var (
				kid, publica string
				llave        jose.JSONWebKey
			)
			if err := filas.Scan(&kid, &publica); err != nil {
				return err
			}
			if err := json.Unmarshal([]byte(publica), &llave); err != nil {
				return fmt.Errorf("leer llave pública %s: %w", kid, err)
			}
			if !llave.IsPublic() {
				return fmt.Errorf("la llave %s guardada como pública no lo es", kid)
			}
			conjunto.Keys = append(conjunto.Keys, llave)
			return nil
		})
	if err != nil {
		return nil, err
	}
	return json.Marshal(conjunto)
}

func (f *Firmante) firmadorVigente(ctx context.Context) (jose.Signer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.firmador != nil && time.Since(f.leida) < vigenciaEnMemoria {
		return f.firmador, nil
	}
	firmador, err := f.cargar(ctx)
	if errors.Is(err, errSinLlave) {
		if err = f.crear(ctx); err == nil {
			firmador, err = f.cargar(ctx)
		}
	}
	if err != nil {
		return nil, err
	}
	f.firmador, f.leida = firmador, time.Now()
	return firmador, nil
}

var errSinLlave = errors.New("no hay llave de firma activa")

func (f *Firmante) cargar(ctx context.Context) (jose.Signer, error) {
	var (
		kid, alg string
		sellada  []byte
	)
	hubo, err := bd.UnaFila(ctx, f.db, "CALL sp_llave_firma_activa(?)", []any{tenants.IDPlataforma}, &kid, &alg, &sellada)
	if err != nil {
		return nil, err
	}
	if !hubo {
		return nil, errSinLlave
	}
	der, err := f.caja.Abrir(sellada, contextoDe(kid))
	if err != nil {
		return nil, fmt.Errorf("abrir llave de firma %s: %w", kid, err)
	}
	privada, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("leer llave de firma %s: %w", kid, err)
	}
	opciones := (&jose.SignerOptions{}).WithType("JWT")
	firmador, err := jose.NewSigner(jose.SigningKey{
		Algorithm: jose.SignatureAlgorithm(alg),
		Key:       jose.JSONWebKey{Key: privada, KeyID: kid, Algorithm: alg, Use: "sig"},
	}, opciones)
	if err != nil {
		return nil, fmt.Errorf("preparar firmador %s: %w", kid, err)
	}
	return firmador, nil
}

// crear genera una llave RSA y la guarda cifrada. Si otra instancia guardó la suya antes,
// el stored procedure conserva esa y esta se descarta.
func (f *Firmante) crear(ctx context.Context) error {
	privada, err := rsa.GenerateKey(rand.Reader, bitsRSA)
	if err != nil {
		return fmt.Errorf("generar llave de firma: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privada)
	if err != nil {
		return fmt.Errorf("codificar llave de firma: %w", err)
	}
	kid := identificadorAleatorio()
	publica, err := json.Marshal(jose.JSONWebKey{Key: &privada.PublicKey, KeyID: kid, Algorithm: algoritmo, Use: "sig"})
	if err != nil {
		return fmt.Errorf("codificar llave pública: %w", err)
	}
	args := append([]any{tenants.IDPlataforma}, auditoria.Actor{}.Args()...)
	args = append(args, kid, algoritmo, string(publica), f.caja.Sellar(der, contextoDe(kid)))
	return bd.Ejecutar(ctx, f.db, "CALL sp_llave_firma_crear(?, ?, ?, ?, ?, ?, ?, ?)", args...)
}

func contextoDe(kid string) string { return "llave-firma:" + kid }

func identificadorAleatorio() string {
	crudo := make([]byte, 16)
	_, _ = rand.Read(crudo) // crypto/rand no falla: si no hay entropía, detiene el proceso
	return hex.EncodeToString(crudo)
}
