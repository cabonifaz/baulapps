package integracion

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
)

var (
	patronCodigo  = regexp.MustCompile(`[A-HJ-NP-Z2-9]{4}(?:-[A-HJ-NP-Z2-9]{4}){3}`)
	patronSecreto = regexp.MustCompile(`<code>([A-Z2-7]{16,64})</code>`)
)

func codigoTOTP(t *testing.T, secreto string, momento time.Time) string {
	t.Helper()
	codigo, err := totp.GenerateCode(secreto, momento)
	if err != nil {
		t.Fatal(err)
	}
	return codigo
}

func TestIngresoConContrasena(t *testing.T) {
	idAcme := crearTenant(t, "it-ing-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-ing-globex", "Globex", tenants.EstadoActivo)
	crearUsuario(t, idAcme, "ana@acme.test", middleware.RolAdminTenant, claveDePrueba)
	crearUsuario(t, idAcme, "sinclave@acme.test", middleware.RolUsuario, "")
	crearUsuario(t, idGlobex, "ana@acme.test", middleware.RolUsuario, "Otra-Clave-De-Globex-9")
	var registro bytes.Buffer
	handler := handlerConSesiones(t, &registro)
	base := "/t/it-ing-acme"
	n := &navegador{t: t, handler: handler}

	pantalla := n.ver(base + "/ingresar")
	exigirEstado(t, pantalla, http.StatusOK)
	exigirTexto(t, pantalla, "Baúl de Acme")
	exigirRedireccion(t, n.ver(base+"/"), base+"/ingresar")

	t.Run("los rechazos son indistinguibles", func(t *testing.T) {
		intentos := map[string]url.Values{
			"contraseña incorrecta":     {"correo": {"ana@acme.test"}, "clave": {"Clave-Equivocada-1"}},
			"correo desconocido":        {"correo": {"nadie@acme.test"}, "clave": {claveDePrueba}},
			"usuario sin contraseña":    {"correo": {"sinclave@acme.test"}, "clave": {""}},
			"contraseña de otro tenant": {"correo": {"ana@acme.test"}, "clave": {"Otra-Clave-De-Globex-9"}},
		}
		for nombre, intento := range intentos {
			w := n.publicar(base+"/ingresar", intento)
			if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "Correo o contraseña incorrectos.") {
				t.Errorf("%s: estado %d", nombre, w.Code)
			}
			if n.cookie != nil {
				t.Fatalf("%s: un intento fallido no debe entregar cookie", nombre)
			}
		}
	})

	n.ingresar(base, " Ana@Acme.Test ", claveDePrueba, base+"/")
	primera := n.cookie
	if primera == nil || !primera.HttpOnly || primera.SameSite != http.SameSiteLaxMode || primera.Path != base+"/" || len(primera.Value) != 43 {
		t.Fatalf("cookie de sesión insegura: %+v", primera)
	}
	inicio := n.ver(base + "/")
	exigirEstado(t, inicio, http.StatusOK)
	exigirTexto(t, inicio, "Hola, Persona ana@acme.test")
	exigirEstado(t, n.ver(base+"/usuarios"), http.StatusOK)
	exigirRedireccion(t, n.ver(base+"/ingresar"), base+"/")

	t.Run("la sesión no sirve en otro tenant", func(t *testing.T) {
		exigirRedireccion(t, n.ver("/t/it-ing-globex/"), "/t/it-ing-globex/ingresar")
		n.cookie = primera
		exigirRedireccion(t, n.ver("/t/it-ing-globex/usuarios"), "/t/it-ing-globex/ingresar")
		n.cookie = primera
		exigirEstado(t, n.publicar("/t/it-ing-globex/usuarios", url.Values{"correo": {"x@x.test"}, "nombre": {"Colado"}, "rol": {"admin_tenant"}}), http.StatusUnauthorized)
		n.cookie = primera
	})

	t.Run("la base no guarda el identificador de la cookie", func(t *testing.T) {
		ctx, cancelar := contexto()
		defer cancelar()
		var copias int
		err := bdMigracion.QueryRowContext(ctx, "SELECT COUNT(*) FROM sesiones WHERE id_hash = ? OR id_hash = ?",
			primera.Value, acceso.HashSesion(primera.Value)).Scan(&copias)
		if err != nil || copias != 1 {
			t.Fatalf("se esperaba solo el sha256 de la sesión: %d, %v", copias, err)
		}
	})

	t.Run("cada ingreso estrena identificador y salir invalida la sesión", func(t *testing.T) {
		n.ingresar(base, "ana@acme.test", claveDePrueba, base+"/")
		segunda := n.cookie
		if segunda.Value == primera.Value {
			t.Fatal("el identificador de sesión debe regenerarse al ingresar")
		}
		n.cookie = primera
		exigirRedireccion(t, n.ver(base+"/"), base+"/ingresar")
		n.cookie = segunda
		exigirRedireccion(t, n.publicar(base+"/salir", nil), base+"/ingresar?aviso=salio")
		if n.cookie != nil {
			t.Fatal("al salir debe borrarse la cookie")
		}
		n.cookie = segunda
		exigirRedireccion(t, n.ver(base+"/"), base+"/ingresar")
	})

	t.Run("cambiar la contraseña cierra las otras sesiones", func(t *testing.T) {
		otro := &navegador{t: t, handler: handler}
		otro.ingresar(base, "ana@acme.test", claveDePrueba, base+"/")
		n.ingresar(base, "ana@acme.test", claveDePrueba, base+"/")
		nueva := "Nueva-Clave-Mejor-77"
		mala := n.publicar(base+"/cuenta/clave", url.Values{"actual": {"no-es"}, "clave": {nueva}, "confirmar": {nueva}})
		exigirEstado(t, mala, http.StatusUnprocessableEntity)
		exigirTexto(t, mala, "La contraseña actual no es correcta.")
		exigirTexto(t, n.publicar(base+"/cuenta/clave", url.Values{"actual": {claveDePrueba}, "clave": {"corta"}, "confirmar": {"corta"}}),
			"más corta que el mínimo")
		exigirTexto(t, n.publicar(base+"/cuenta/clave", url.Values{"actual": {claveDePrueba}, "clave": {nueva}, "confirmar": {nueva + "x"}}),
			"no coinciden")
		exigirRedireccion(t, n.publicar(base+"/cuenta/clave", url.Values{"actual": {claveDePrueba}, "clave": {nueva}, "confirmar": {nueva}}),
			base+"/cuenta?aviso=clave-cambiada")
		exigirEstado(t, n.ver(base+"/cuenta"), http.StatusOK)
		exigirRedireccion(t, otro.ver(base+"/"), base+"/ingresar")
		exigirEstado(t, otro.publicar(base+"/ingresar", url.Values{"correo": {"ana@acme.test"}, "clave": {claveDePrueba}}), http.StatusUnauthorized)
		otro.ingresar(base, "ana@acme.test", nueva, base+"/")
	})

	eventos := n.ver(base + "/configuracion/eventos")
	for _, esperado := range []string{"login_exitoso", "login_fallido", "sesion_cerrada", "clave_cambiada", "correo desconocido"} {
		exigirTexto(t, eventos, esperado)
	}
	for _, secreto := range []string{claveDePrueba, "Clave-Equivocada-1", "Nueva-Clave-Mejor-77", primera.Value} {
		if strings.Contains(registro.String(), secreto) || strings.Contains(eventos.Body.String(), secreto) {
			t.Fatalf("un secreto (%q) quedó en los logs o en los eventos", secreto)
		}
	}
}

func TestBloqueoPorIntentosYCodigoDeAcceso(t *testing.T) {
	idAcme := crearTenant(t, "it-blo-acme", "Acme", tenants.EstadoActivo)
	idAdmin := crearUsuario(t, idAcme, "admin@acme.test", middleware.RolAdminTenant, claveDePrueba)
	idAna := crearUsuario(t, idAcme, "ana@acme.test", middleware.RolUsuario, claveDePrueba)
	ctx, cancelar := contexto()
	defer cancelar()
	politica := tenants.Seguridad{SesionMinutos: 60, ClaveLongitudMinima: 12, ClaveRequiereNumero: true, MaxIntentos: 3, BloqueoMinutos: 30}
	if err := tenants.NuevoRepositorio(bdApp).ActualizarSeguridad(ctx, idAcme, actorDePrueba, politica); err != nil {
		t.Fatal(err)
	}
	handler := handlerConSesiones(t, io.Discard)
	base := "/t/it-blo-acme"
	ana := &navegador{t: t, handler: handler}
	admin := &navegador{t: t, handler: handler}
	admin.ingresar(base, "admin@acme.test", claveDePrueba, base+"/")
	ana.ingresar(base, "ana@acme.test", claveDePrueba, base+"/")
	sesionPrevia := ana.cookie

	intruso := &navegador{t: t, handler: handler}
	for range 3 {
		exigirEstado(t, intruso.publicar(base+"/ingresar", url.Values{"correo": {"ana@acme.test"}, "clave": {"Adivinando-123"}}), http.StatusUnauthorized)
	}
	bloqueada := intruso.publicar(base+"/ingresar", url.Values{"correo": {"ana@acme.test"}, "clave": {claveDePrueba}})
	exigirEstado(t, bloqueada, http.StatusUnauthorized)
	exigirTexto(t, bloqueada, "Correo o contraseña incorrectos.")
	ana.cookie = sesionPrevia
	exigirRedireccion(t, ana.ver(base+"/"), base+"/ingresar")
	exigirTexto(t, admin.ver(base+"/usuarios"), "Bloqueado temporalmente")
	exigirTexto(t, admin.ver(base+"/configuracion/eventos"), "cuenta_bloqueada")

	// La administradora genera un código de acceso; solo se ve una vez y desbloquea la cuenta.
	rutaAna := base + "/usuarios/" + strconv.FormatInt(idAna, 10)
	pantalla := admin.publicar(rutaAna+"/codigo", nil)
	exigirEstado(t, pantalla, http.StatusOK)
	codigo := patronCodigo.FindString(pantalla.Body.String())
	if codigo == "" {
		t.Fatalf("la pantalla no muestra el código. Cuerpo: %.400s", pantalla.Body.String())
	}
	var guardado string
	if err := bdMigracion.QueryRowContext(ctx, "SELECT codigo_hash FROM codigos_acceso WHERE usuario_id = ?", idAna).Scan(&guardado); err != nil ||
		guardado != acceso.HashCodigo(codigo) || strings.Contains(guardado, codigo) {
		t.Fatalf("en la base solo debe quedar el sha256 del código: %q, %v", guardado, err)
	}

	nueva := "Recuperada-Clave-88"
	formulario := func(correo, cod, clave string) url.Values {
		return url.Values{"correo": {correo}, "codigo": {cod}, "clave": {clave}, "confirmar": {clave}}
	}
	exigirEstado(t, ana.ver(base+"/recuperar"), http.StatusOK)
	exigirTexto(t, ana.publicar(base+"/recuperar", formulario("ana@acme.test", codigo, "sin numeros largos")), "al menos un número")
	malos := map[string]url.Values{
		"código equivocado":  formulario("ana@acme.test", "AAAA-BBBB-CCCC-DDDD", nueva),
		"correo de otro":     formulario("admin@acme.test", codigo, nueva),
		"correo inexistente": formulario("nadie@acme.test", codigo, nueva),
	}
	for nombre, malo := range malos {
		w := ana.publicar(base+"/recuperar", malo)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "no son válidos, o el código ya venció") {
			t.Errorf("%s: estado %d", nombre, w.Code)
		}
	}
	exigirEstado(t, ana.publicar("/t/plataforma/recuperar", formulario("ana@acme.test", codigo, nueva)), http.StatusUnprocessableEntity)

	exigirRedireccion(t, ana.publicar(base+"/recuperar", formulario("ana@acme.test", strings.ToLower(codigo), nueva)), base+"/ingresar?aviso=clave-definida")
	exigirEstado(t, ana.publicar(base+"/recuperar", formulario("ana@acme.test", codigo, "Otra-Vez-Clave-99")), http.StatusUnprocessableEntity)
	ana.ingresar(base, "ana@acme.test", nueva, base+"/")
	exigirEstado(t, ana.publicar(base+"/ingresar", url.Values{"correo": {"ana@acme.test"}, "clave": {claveDePrueba}}), http.StatusUnauthorized)

	t.Run("un código se anula tras cinco intentos fallidos", func(t *testing.T) {
		repoAcceso := acceso.NuevoRepositorio(bdApp)
		bueno, hashBueno := acceso.NuevoCodigo()
		if err := repoAcceso.CrearCodigo(ctx, idAcme, actorCon(idAdmin), idAna, hashBueno); err != nil {
			t.Fatal(err)
		}
		clave, _ := acceso.HashClave(nueva)
		for range 5 {
			exigirCodigo(t, repoAcceso.ConsumirCodigo(ctx, idAcme, actorDePrueba, "ana@acme.test", acceso.HashCodigo("ZZZZ-ZZZZ-ZZZZ-ZZZZ"), clave), "CODIGO_ACCESO_INVALIDO")
		}
		exigirCodigo(t, repoAcceso.ConsumirCodigo(ctx, idAcme, actorDePrueba, "ana@acme.test", acceso.HashCodigo(bueno), clave), "CODIGO_ACCESO_INVALIDO")
	})

	t.Run("un código vencido no sirve", func(t *testing.T) {
		repoAcceso := acceso.NuevoRepositorio(bdApp)
		vencido, hashVencido := acceso.NuevoCodigo()
		if err := repoAcceso.CrearCodigo(ctx, idAcme, actorCon(idAdmin), idAna, hashVencido); err != nil {
			t.Fatal(err)
		}
		if _, err := bdMigracion.ExecContext(ctx, "UPDATE codigos_acceso SET expira_en = UTC_TIMESTAMP(6) - INTERVAL 1 MINUTE WHERE usuario_id = ?", idAna); err != nil {
			t.Fatal(err)
		}
		clave, _ := acceso.HashClave(nueva)
		exigirCodigo(t, repoAcceso.ConsumirCodigo(ctx, idAcme, actorDePrueba, "ana@acme.test", acceso.HashCodigo(vencido), clave), "CODIGO_ACCESO_INVALIDO")
	})

	t.Run("una sesión vencida deja de servir", func(t *testing.T) {
		exigirEstado(t, ana.ver(base+"/"), http.StatusOK)
		if _, err := bdMigracion.ExecContext(ctx, "UPDATE sesiones SET expira_en = UTC_TIMESTAMP(6) - INTERVAL 1 MINUTE WHERE usuario_id = ?", idAna); err != nil {
			t.Fatal(err)
		}
		exigirRedireccion(t, ana.ver(base+"/"), base+"/ingresar")
	})

	t.Run("un usuario desactivado pierde el acceso al instante", func(t *testing.T) {
		ana.ingresar(base, "ana@acme.test", nueva, base+"/")
		exigirRedireccion(t, admin.publicar(rutaAna, url.Values{"nombre": {"Ana"}, "rol": {"usuario"}, "estado": {"inactivo"}}), rutaAna+"?aviso=guardado")
		exigirRedireccion(t, ana.ver(base+"/"), base+"/ingresar")
		exigirEstado(t, ana.publicar(base+"/ingresar", url.Values{"correo": {"ana@acme.test"}, "clave": {nueva}}), http.StatusUnauthorized)
	})
}

func TestVerificacionEnDosPasos(t *testing.T) {
	idAcme := crearTenant(t, "it-mfa-acme", "Acme", tenants.EstadoActivo)
	idAdmin := crearUsuario(t, idAcme, "admin@acme.test", middleware.RolAdminTenant, claveDePrueba)
	crearUsuario(t, idAcme, "luis@acme.test", middleware.RolUsuario, claveDePrueba)
	handler := handlerConSesiones(t, io.Discard)
	base := "/t/it-mfa-acme"
	n := &navegador{t: t, handler: handler}
	n.ingresar(base, "admin@acme.test", claveDePrueba, base+"/")

	exigirTexto(t, n.ver(base+"/cuenta/mfa"), "Configurar")
	exigirEstado(t, n.ver(base+"/cuenta/mfa/qr"), http.StatusNotFound)
	exigirRedireccion(t, n.publicar(base+"/cuenta/mfa/iniciar", nil), base+"/cuenta/mfa")
	pendiente := n.ver(base + "/cuenta/mfa")
	hallazgo := patronSecreto.FindStringSubmatch(pendiente.Body.String())
	if hallazgo == nil {
		t.Fatalf("la pantalla no muestra la clave para la app. Cuerpo: %.500s", pendiente.Body.String())
	}
	secreto := hallazgo[1]
	qr := n.ver(base + "/cuenta/mfa/qr")
	if qr.Code != http.StatusOK || qr.Header().Get("Content-Type") != "image/png" || qr.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("QR: estado %d, cabeceras %v", qr.Code, qr.Header())
	}

	ctx, cancelar := contexto()
	defer cancelar()
	var cifrado []byte
	if err := bdMigracion.QueryRowContext(ctx, "SELECT secreto_cifrado FROM usuario_mfa WHERE usuario_id = ?", idAdmin).Scan(&cifrado); err != nil ||
		bytes.Contains(cifrado, []byte(secreto)) {
		t.Fatalf("el secreto TOTP debe guardarse cifrado: %v", err)
	}

	exigirTexto(t, n.publicar(base+"/cuenta/mfa/confirmar", url.Values{"codigo": {"000000"}}), "El código no es válido")
	antes := n.cookie.Value
	ahora := time.Now()
	exigirRedireccion(t, n.publicar(base+"/cuenta/mfa/confirmar", url.Values{"codigo": {codigoTOTP(t, secreto, ahora)}}), base+"/cuenta/mfa?aviso=mfa-activo")
	if n.cookie.Value == antes {
		t.Fatal("al activar el MFA la sesión debe cambiar de identificador")
	}
	activa := n.ver(base + "/cuenta/mfa")
	exigirTexto(t, activa, "está activa")
	if strings.Contains(activa.Body.String(), secreto) {
		t.Fatal("una vez activo, el secreto no debe volver a mostrarse")
	}
	exigirEstado(t, n.ver(base+"/cuenta/mfa/qr"), http.StatusNotFound)
	exigirEstado(t, n.publicar(base+"/cuenta/mfa/iniciar", nil), http.StatusUnprocessableEntity)
	exigirRedireccion(t, n.publicar(base+"/salir", nil), base+"/ingresar?aviso=salio")

	t.Run("con solo la contraseña no se entra", func(t *testing.T) {
		n.ingresar(base, "admin@acme.test", claveDePrueba, base+"/ingresar/mfa")
		exigirRedireccion(t, n.ver(base+"/"), base+"/ingresar/mfa")
		exigirRedireccion(t, n.ver(base+"/usuarios"), base+"/ingresar/mfa")
		exigirRedireccion(t, n.ver(base+"/cuenta/mfa"), base+"/ingresar/mfa")
		exigirEstado(t, n.publicar(base+"/usuarios", url.Values{"correo": {"x@acme.test"}, "nombre": {"Colado"}, "rol": {"usuario"}}), http.StatusUnauthorized)
		exigirEstado(t, n.publicar(base+"/cuenta/clave", url.Values{"actual": {claveDePrueba}}), http.StatusUnauthorized)
		exigirEstado(t, n.publicar(base+"/cuenta/mfa/iniciar", nil), http.StatusUnauthorized)
		exigirEstado(t, n.ver(base+"/ingresar/mfa"), http.StatusOK)

		// El código con el que se activó ya se usó: no sirve otra vez.
		repetido := n.publicar(base+"/ingresar/mfa", url.Values{"codigo": {codigoTOTP(t, secreto, ahora)}})
		exigirEstado(t, repetido, http.StatusUnauthorized)
		exigirTexto(t, repetido, "El código no es válido")
		exigirEstado(t, n.publicar(base+"/ingresar/mfa", url.Values{"codigo": {"123456"}}), http.StatusUnauthorized)

		pendienteMFA := n.cookie.Value
		exigirRedireccion(t, n.publicar(base+"/ingresar/mfa", url.Values{"codigo": {codigoTOTP(t, secreto, ahora.Add(30*time.Second))}}), base+"/")
		if n.cookie.Value == pendienteMFA {
			t.Fatal("tras el segundo paso la sesión debe cambiar de identificador")
		}
		exigirEstado(t, n.ver(base+"/usuarios"), http.StatusOK)
		exigirTexto(t, n.ver(base+"/configuracion/eventos"), "mfa_activado")
	})

	t.Run("el código de otra persona no sirve", func(t *testing.T) {
		luis := &navegador{t: t, handler: handler}
		luis.ingresar(base, "luis@acme.test", claveDePrueba, base+"/")
		exigirRedireccion(t, luis.publicar(base+"/cuenta/mfa/iniciar", nil), base+"/cuenta/mfa")
		exigirTexto(t, luis.publicar(base+"/cuenta/mfa/confirmar", url.Values{"codigo": {codigoTOTP(t, secreto, time.Now().Add(60*time.Second))}}),
			"El código no es válido")
	})

	t.Run("MFA obligatorio fuerza a configurarlo", func(t *testing.T) {
		politica := tenants.Seguridad{MFAObligatorio: true, SesionMinutos: 60, ClaveLongitudMinima: 12, MaxIntentos: 5, BloqueoMinutos: 15}
		if err := tenants.NuevoRepositorio(bdApp).ActualizarSeguridad(ctx, idAcme, actorDePrueba, politica); err != nil {
			t.Fatal(err)
		}
		luis := &navegador{t: t, handler: handler}
		luis.ingresar(base, "luis@acme.test", claveDePrueba, base+"/")
		exigirRedireccion(t, luis.ver(base+"/"), base+"/cuenta/mfa")
		exigirRedireccion(t, luis.ver(base+"/cuenta"), base+"/cuenta/mfa")
		exigirEstado(t, luis.publicar(base+"/cuenta/clave", url.Values{"actual": {claveDePrueba}}), http.StatusUnauthorized)
		obligado := luis.ver(base + "/cuenta/mfa")
		exigirTexto(t, obligado, "Tu organización exige la verificación en dos pasos")
		secretoLuis := patronSecreto.FindStringSubmatch(obligado.Body.String())[1]
		exigirRedireccion(t, luis.publicar(base+"/cuenta/mfa/confirmar", url.Values{"codigo": {codigoTOTP(t, secretoLuis, time.Now())}}),
			base+"/cuenta/mfa?aviso=mfa-activo")
		exigirEstado(t, luis.ver(base+"/"), http.StatusOK)
	})

	t.Run("la administradora restablece el MFA de un usuario", func(t *testing.T) {
		luis := &navegador{t: t, handler: handler}
		luis.ingresar(base, "luis@acme.test", claveDePrueba, base+"/ingresar/mfa")
		lista, _, err := usuarios.NuevoRepositorio(bdApp).Listar(ctx, idAcme, "luis", 1, 5)
		if err != nil || len(lista) != 1 || !lista[0].MFAActivo {
			t.Fatalf("luis debe tener MFA activo: %+v, %v", lista, err)
		}
		rutaLuis := base + "/usuarios/" + strconv.FormatInt(lista[0].ID, 10)
		exigirTexto(t, n.ver(rutaLuis), "Restablecer verificación en dos pasos")
		exigirRedireccion(t, n.publicar(rutaLuis+"/mfa/restablecer", nil), rutaLuis+"?aviso=mfa-restablecido")
		exigirRedireccion(t, luis.ver(base+"/ingresar/mfa"), base+"/")
		luis.ingresar(base, "luis@acme.test", claveDePrueba, base+"/")
		exigirRedireccion(t, luis.ver(base+"/"), base+"/cuenta/mfa")
	})
}

func TestAdministracionDeUsuariosPorWeb(t *testing.T) {
	idAcme := crearTenant(t, "it-uw-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-uw-globex", "Globex", tenants.EstadoActivo)
	idAdmin := crearUsuario(t, idAcme, "admin@acme.test", middleware.RolAdminTenant, claveDePrueba)
	crearUsuario(t, idAcme, "comun@acme.test", middleware.RolUsuario, claveDePrueba)
	crearUsuario(t, idGlobex, "admin@globex.test", middleware.RolAdminTenant, claveDePrueba)
	idAjeno := crearUsuario(t, idGlobex, "secreta@globex.test", middleware.RolUsuario, "")
	handler := handlerConSesiones(t, io.Discard)
	base := "/t/it-uw-acme"
	admin := &navegador{t: t, handler: handler}
	admin.ingresar(base, "admin@acme.test", claveDePrueba, base+"/")

	// El formulario intenta colar otro tenant: se ignora y el usuario nace en Acme.
	alta := url.Values{"correo": {"nueva@acme.test"}, "nombre": {"Nueva Persona"}, "rol": {"usuario"},
		"tenant_id": {strconv.FormatInt(idGlobex, 10)}}
	creado := admin.publicar(base+"/usuarios", alta)
	exigirEstado(t, creado, http.StatusSeeOther)
	rutaNueva := strings.TrimSuffix(creado.Header().Get("Location"), "?aviso=usuario-creado")
	exigirTexto(t, admin.ver(rutaNueva+"?aviso=usuario-creado"), "Genera su código de acceso")
	duplicado := admin.publicar(base+"/usuarios", alta)
	exigirEstado(t, duplicado, http.StatusUnprocessableEntity)
	exigirTexto(t, duplicado, "Ya existe un usuario con ese correo.")
	exigirTexto(t, admin.publicar(base+"/usuarios", url.Values{"correo": {"s@acme.test"}, "nombre": {"Super"}, "rol": {"super_admin"}}),
		"No tienes permiso")
	listado := admin.ver(base + "/usuarios?buscar=Nueva")
	exigirTexto(t, listado, "nueva@acme.test")
	exigirTexto(t, listado, "Sin contraseña")
	if strings.Contains(admin.ver(base+"/usuarios").Body.String(), "globex.test") {
		t.Fatal("el listado de Acme muestra usuarios de Globex")
	}

	t.Run("un usuario de otro tenant no existe para este", func(t *testing.T) {
		rutaAjena := base + "/usuarios/" + strconv.FormatInt(idAjeno, 10)
		exigirEstado(t, admin.ver(rutaAjena), http.StatusNotFound)
		exigirEstado(t, admin.publicar(rutaAjena, url.Values{"nombre": {"Tomada"}, "rol": {"admin_tenant"}, "estado": {"activo"}}), http.StatusNotFound)
		exigirEstado(t, admin.publicar(rutaAjena+"/codigo", nil), http.StatusNotFound)
		exigirEstado(t, admin.publicar(rutaAjena+"/mfa/restablecer", nil), http.StatusNotFound)
		ctx, cancelar := contexto()
		defer cancelar()
		ajena, err := usuarios.NuevoRepositorio(bdApp).Obtener(ctx, idGlobex, idAjeno)
		var codigos int
		_ = bdMigracion.QueryRowContext(ctx, "SELECT COUNT(*) FROM codigos_acceso WHERE usuario_id = ?", idAjeno).Scan(&codigos)
		if err != nil || ajena.Rol != middleware.RolUsuario || codigos != 0 {
			t.Fatalf("la usuaria de Globex fue alterada desde Acme: %+v, %d códigos, %v", ajena, codigos, err)
		}
	})

	t.Run("reglas sobre uno mismo", func(t *testing.T) {
		propia := base + "/usuarios/" + strconv.FormatInt(idAdmin, 10)
		exigirTexto(t, admin.ver(propia), "no puedes cambiar tu rol ni desactivarte")
		rechazo := admin.publicar(propia, url.Values{"nombre": {"Admin"}, "rol": {"usuario"}, "estado": {"activo"}})
		exigirEstado(t, rechazo, http.StatusUnprocessableEntity)
		exigirTexto(t, rechazo, "No puedes cambiar tu propio rol")
	})

	t.Run("un usuario común no administra", func(t *testing.T) {
		comun := &navegador{t: t, handler: handler}
		comun.ingresar(base, "comun@acme.test", claveDePrueba, base+"/")
		exigirEstado(t, comun.ver(base+"/usuarios"), http.StatusForbidden)
		exigirEstado(t, comun.publicar(rutaNueva+"/codigo", nil), http.StatusForbidden)
		exigirEstado(t, comun.ver(base+"/configuracion/eventos"), http.StatusForbidden)
		exigirEstado(t, comun.ver(base+"/cuenta"), http.StatusOK)
		if strings.Contains(comun.ver(base+"/").Body.String(), "/usuarios") {
			t.Fatal("el menú de administración no debe mostrarse a un usuario común")
		}
	})

	if strings.Contains(admin.ver(base+"/configuracion/eventos").Body.String(), "globex.test") {
		t.Fatal("los eventos de seguridad de Acme muestran datos de Globex")
	}
	exigirTexto(t, admin.ver(base+"/configuracion/auditoria"), "usuario.crear")
}
