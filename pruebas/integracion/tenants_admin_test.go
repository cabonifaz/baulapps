package integracion

import (
	"errors"
	"strings"
	"testing"

	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/marca"
	"github.com/cabonifaz/baulapps/internal/tenants"
)

func TestSPTenantCrearDejaLaConfiguracionPorDefecto(t *testing.T) {
	id := crearTenant(t, "it-nuevo", "Nuevo SA", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	identidad, err := repositorio.Identidad(ctx, id)
	if err != nil || identidad.Codigo != "it-nuevo" || identidad.Nombre != "Nuevo SA" || identidad.Estado != tenants.EstadoActivo {
		t.Fatalf("identidad: %+v, %v", identidad, err)
	}
	preferencias, err := repositorio.Preferencias(ctx, id)
	if err != nil || preferencias.ZonaHoraria != "America/Lima" || preferencias.Idioma != "es" {
		t.Fatalf("preferencias: %+v, %v", preferencias, err)
	}
	seguridad, err := repositorio.Seguridad(ctx, id)
	if err != nil || seguridad.ClaveLongitudMinima != 12 || seguridad.MaxIntentos != 5 || seguridad.SesionMinutos != 480 {
		t.Fatalf("seguridad: %+v, %v", seguridad, err)
	}
	for _, estado := range []string{marca.EstadoBorrador, marca.EstadoPublicada} {
		m, err := marca.NuevoRepositorio(bdApp).Obtener(ctx, id, estado)
		if err != nil || m.Primario != marca.PrimarioPorDefecto || m.Logo != "" {
			t.Fatalf("marca %s: %+v, %v", estado, m, err)
		}
	}
}

func TestSPTenantCrearValidaYRechaza(t *testing.T) {
	existente := crearTenant(t, "it-existe", "Existe SA", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()
	if err := repositorio.ActualizarIdentidad(ctx, existente, actorDePrueba,
		tenants.Identidad{Nombre: "Existe SA", RUC: "20123456789"}); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre       string
		plataformaID int64
		datos        tenants.Identidad
		codigo       string
	}{
		{"desde otro tenant", existente, tenants.Identidad{Codigo: "it-x", Nombre: "Equis"}, "NO_AUTORIZADO"},
		{"código con mayúsculas", 1, tenants.Identidad{Codigo: "IT-X", Nombre: "Equis"}, "TENANT_CODIGO_INVALIDO"},
		{"código con espacios", 1, tenants.Identidad{Codigo: "it x", Nombre: "Equis"}, "TENANT_CODIGO_INVALIDO"},
		{"código vacío", 1, tenants.Identidad{Codigo: "", Nombre: "Equis"}, "TENANT_CODIGO_INVALIDO"},
		{"código reservado", 1, tenants.Identidad{Codigo: "www", Nombre: "Equis"}, "TENANT_CODIGO_RESERVADO"},
		{"código duplicado", 1, tenants.Identidad{Codigo: "it-existe", Nombre: "Equis"}, "TENANT_CODIGO_DUPLICADO"},
		{"nombre corto", 1, tenants.Identidad{Codigo: "it-x", Nombre: "E"}, "TENANT_NOMBRE_INVALIDO"},
		{"RUC con letras", 1, tenants.Identidad{Codigo: "it-x", Nombre: "Equis", RUC: "2012345678A"}, "TENANT_RUC_INVALIDO"},
		{"RUC duplicado", 1, tenants.Identidad{Codigo: "it-x", Nombre: "Equis", RUC: "20123456789"}, "TENANT_RUC_DUPLICADO"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := repositorio.Crear(ctx, caso.plataformaID, actorDePrueba, caso.datos)
			exigirCodigo(t, err, caso.codigo)
		})
	}
	if _, err := repositorio.BuscarPorCodigo(ctx, "it-x"); !errors.Is(err, tenants.ErrNoEncontrado) {
		t.Fatalf("un alta rechazada no debe dejar el tenant creado: %v", err)
	}
}

func TestSPTenantListarSoloDesdePlataforma(t *testing.T) {
	idAcme := crearTenant(t, "it-lista-acme", "Listado Acme", tenants.EstadoActivo)
	crearTenant(t, "it-lista-globex", "Listado Globex", tenants.EstadoSuspendido)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	_, _, err := repositorio.Listar(ctx, idAcme, "", 1, 25)
	exigirCodigo(t, err, "NO_AUTORIZADO")

	lista, total, err := repositorio.Listar(ctx, tenants.IDPlataforma, "Listado", 1, 25)
	if err != nil || total != 2 || len(lista) != 2 {
		t.Fatalf("búsqueda: %d filas, total %d, %v", len(lista), total, err)
	}
	if lista[0].Nombre != "Listado Acme" || !lista[0].Activo() || lista[1].Activo() {
		t.Fatalf("orden o estado inesperado: %+v", lista)
	}

	pagina, total, err := repositorio.Listar(ctx, tenants.IDPlataforma, "Listado", 2, 1)
	if err != nil || total != 2 || len(pagina) != 1 || pagina[0].Nombre != "Listado Globex" {
		t.Fatalf("paginación: %+v, total %d, %v", pagina, total, err)
	}
}

func TestSPTenantCambiarEstado(t *testing.T) {
	id := crearTenant(t, "it-estado", "Estado SA", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	exigirCodigo(t, repositorio.CambiarEstado(ctx, id, actorDePrueba, id, tenants.EstadoSuspendido), "NO_AUTORIZADO")
	exigirCodigo(t, repositorio.CambiarEstado(ctx, 1, actorDePrueba, 1, tenants.EstadoSuspendido), "TENANT_PLATAFORMA_PROTEGIDO")
	exigirCodigo(t, repositorio.CambiarEstado(ctx, 1, actorDePrueba, id, "borrado"), "TENANT_ESTADO_INVALIDO")
	exigirCodigo(t, repositorio.CambiarEstado(ctx, 1, actorDePrueba, 999999999, tenants.EstadoSuspendido), "TENANT_NO_ENCONTRADO")

	for _, estado := range []string{tenants.EstadoSuspendido, tenants.EstadoActivo} {
		if err := repositorio.CambiarEstado(ctx, 1, actorDePrueba, id, estado); err != nil {
			t.Fatalf("cambiar a %s: %v", estado, err)
		}
		identidad, err := repositorio.Identidad(ctx, id)
		if err != nil || identidad.Estado != estado {
			t.Fatalf("estado tras el cambio: %+v, %v", identidad, err)
		}
	}
}

func TestSPIdentidadActualizarAislaTenants(t *testing.T) {
	idAcme := crearTenant(t, "it-id-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-id-globex", "Globex", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	nuevos := tenants.Identidad{Nombre: "Acme Renovada", RazonSocial: "Acme Renovada S.A.C.", RUC: "20999999991"}
	if err := repositorio.ActualizarIdentidad(ctx, idAcme, actorDePrueba, nuevos); err != nil {
		t.Fatal(err)
	}
	acme, _ := repositorio.Identidad(ctx, idAcme)
	if acme.Nombre != "Acme Renovada" || acme.RUC != "20999999991" || acme.Codigo != "it-id-acme" {
		t.Fatalf("acme: %+v", acme)
	}
	globex, _ := repositorio.Identidad(ctx, idGlobex)
	if globex.Nombre != "Globex" || globex.RUC != "" {
		t.Fatalf("el cambio de un tenant alteró a otro: %+v", globex)
	}

	exigirCodigo(t, repositorio.ActualizarIdentidad(ctx, idGlobex, actorDePrueba,
		tenants.Identidad{Nombre: "Globex", RUC: "20999999991"}), "TENANT_RUC_DUPLICADO")
	exigirCodigo(t, repositorio.ActualizarIdentidad(ctx, idGlobex, actorDePrueba,
		tenants.Identidad{Nombre: "G"}), "TENANT_NOMBRE_INVALIDO")
	exigirCodigo(t, repositorio.ActualizarIdentidad(ctx, 999999999, actorDePrueba,
		tenants.Identidad{Nombre: "Nadie"}), "TENANT_NO_ENCONTRADO")
}

func TestSPPreferenciasYSeguridad(t *testing.T) {
	idAcme := crearTenant(t, "it-pref-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-pref-globex", "Globex", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	if err := repositorio.ActualizarPreferencias(ctx, idAcme, actorDePrueba,
		tenants.Preferencias{ZonaHoraria: "Europe/Madrid", Idioma: "en"}); err != nil {
		t.Fatal(err)
	}
	exigirCodigo(t, repositorio.ActualizarPreferencias(ctx, idAcme, actorDePrueba,
		tenants.Preferencias{ZonaHoraria: "Marte/Olimpo", Idioma: "es"}), "PREFERENCIAS_ZONA_INVALIDA")
	exigirCodigo(t, repositorio.ActualizarPreferencias(ctx, idAcme, actorDePrueba,
		tenants.Preferencias{ZonaHoraria: "America/Lima", Idioma: "fr"}), "PREFERENCIAS_IDIOMA_INVALIDO")

	estricta := tenants.Seguridad{MFAObligatorio: true, SesionMinutos: 30, ClaveLongitudMinima: 16,
		ClaveRequiereMayuscula: true, ClaveRequiereNumero: true, ClaveRequiereSimbolo: true, MaxIntentos: 3, BloqueoMinutos: 60}
	if err := repositorio.ActualizarSeguridad(ctx, idAcme, actorDePrueba, estricta); err != nil {
		t.Fatal(err)
	}
	fueraDeRango := []struct {
		cambiar func(*tenants.Seguridad)
		codigo  string
	}{
		{func(s *tenants.Seguridad) { s.SesionMinutos = 4 }, "SEGURIDAD_SESION_INVALIDA"},
		{func(s *tenants.Seguridad) { s.ClaveLongitudMinima = 8 }, "SEGURIDAD_LONGITUD_INVALIDA"},
		{func(s *tenants.Seguridad) { s.MaxIntentos = 50 }, "SEGURIDAD_INTENTOS_INVALIDOS"},
		{func(s *tenants.Seguridad) { s.BloqueoMinutos = 0 }, "SEGURIDAD_BLOQUEO_INVALIDO"},
	}
	for _, caso := range fueraDeRango {
		invalida := estricta
		caso.cambiar(&invalida)
		exigirCodigo(t, repositorio.ActualizarSeguridad(ctx, idAcme, actorDePrueba, invalida), caso.codigo)
	}

	preferenciasAcme, _ := repositorio.Preferencias(ctx, idAcme)
	seguridadAcme, _ := repositorio.Seguridad(ctx, idAcme)
	if preferenciasAcme.ZonaHoraria != "Europe/Madrid" || preferenciasAcme.Idioma != "en" || seguridadAcme != estricta {
		t.Fatalf("acme: %+v %+v", preferenciasAcme, seguridadAcme)
	}
	preferenciasGlobex, _ := repositorio.Preferencias(ctx, idGlobex)
	seguridadGlobex, _ := repositorio.Seguridad(ctx, idGlobex)
	if preferenciasGlobex.ZonaHoraria != "America/Lima" || seguridadGlobex.MFAObligatorio || seguridadGlobex.SesionMinutos != 480 {
		t.Fatalf("la configuración de un tenant alteró a otro: %+v %+v", preferenciasGlobex, seguridadGlobex)
	}
}

func TestSPCamposPersonalizadosAislaTenants(t *testing.T) {
	idAcme := crearTenant(t, "it-campo-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-campo-globex", "Globex", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	idArea, err := repositorio.CrearCampo(ctx, idAcme, actorDePrueba, tenants.Campo{
		Clave: "area", Etiqueta: "Área", Tipo: tenants.TipoLista, Opciones: []string{"Ventas", "Soporte"}, Orden: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.CrearCampo(ctx, idAcme, actorDePrueba,
		tenants.Campo{Clave: "dni", Etiqueta: "DNI", Tipo: "texto", Obligatorio: true, Orden: 1}); err != nil {
		t.Fatal(err)
	}
	// La misma clave puede existir en otro tenant.
	if _, err := repositorio.CrearCampo(ctx, idGlobex, actorDePrueba,
		tenants.Campo{Clave: "area", Etiqueta: "Zona", Tipo: "texto"}); err != nil {
		t.Fatal(err)
	}

	rechazos := []struct {
		campo  tenants.Campo
		codigo string
	}{
		{tenants.Campo{Clave: "area", Etiqueta: "Otra", Tipo: "texto"}, "CAMPO_CLAVE_DUPLICADA"},
		{tenants.Campo{Clave: "Con Espacios", Etiqueta: "X", Tipo: "texto"}, "CAMPO_CLAVE_INVALIDA"},
		{tenants.Campo{Clave: "sin_etiqueta", Etiqueta: "", Tipo: "texto"}, "CAMPO_ETIQUETA_INVALIDA"},
		{tenants.Campo{Clave: "tipo_raro", Etiqueta: "X", Tipo: "archivo"}, "CAMPO_TIPO_INVALIDO"},
		{tenants.Campo{Clave: "lista_vacia", Etiqueta: "X", Tipo: tenants.TipoLista}, "CAMPO_OPCIONES_INVALIDAS"},
		{tenants.Campo{Clave: "orden_malo", Etiqueta: "X", Tipo: "texto", Orden: 5000}, "CAMPO_ORDEN_INVALIDO"},
		{tenants.Campo{Clave: "opcion_larga", Etiqueta: "X", Tipo: tenants.TipoLista,
			Opciones: []string{strings.Repeat("a", 81)}}, "CAMPO_OPCIONES_INVALIDAS"},
	}
	for _, caso := range rechazos {
		_, err := repositorio.CrearCampo(ctx, idAcme, actorDePrueba, caso.campo)
		exigirCodigo(t, err, caso.codigo)
	}

	camposAcme, err := repositorio.Campos(ctx, idAcme)
	if err != nil || len(camposAcme) != 2 || camposAcme[0].Clave != "dni" || camposAcme[1].Clave != "area" ||
		len(camposAcme[1].Opciones) != 2 || !camposAcme[0].Obligatorio {
		t.Fatalf("campos de acme: %+v, %v", camposAcme, err)
	}

	// Otro tenant no puede modificar ni eliminar un campo ajeno.
	intento := tenants.Campo{ID: idArea, Etiqueta: "Secuestrado", Opciones: []string{"x"}, Activo: true}
	exigirCodigo(t, repositorio.ActualizarCampo(ctx, idGlobex, actorDePrueba, intento), "CAMPO_NO_ENCONTRADO")
	exigirCodigo(t, repositorio.EliminarCampo(ctx, idGlobex, actorDePrueba, idArea), "CAMPO_NO_ENCONTRADO")

	cambio := tenants.Campo{ID: idArea, Etiqueta: "Área de trabajo", Opciones: []string{"Ventas"}, Orden: 0, Activo: false}
	if err := repositorio.ActualizarCampo(ctx, idAcme, actorDePrueba, cambio); err != nil {
		t.Fatal(err)
	}
	camposAcme, _ = repositorio.Campos(ctx, idAcme)
	if camposAcme[0].Etiqueta != "Área de trabajo" || camposAcme[0].Activo || len(camposAcme[0].Opciones) != 1 {
		t.Fatalf("campo actualizado: %+v", camposAcme[0])
	}
	if err := repositorio.EliminarCampo(ctx, idAcme, actorDePrueba, idArea); err != nil {
		t.Fatal(err)
	}
	camposGlobex, _ := repositorio.Campos(ctx, idGlobex)
	if len(camposGlobex) != 1 || camposGlobex[0].Etiqueta != "Zona" {
		t.Fatalf("los campos de globex cambiaron: %+v", camposGlobex)
	}
}

func TestSPCamposPersonalizadosLimite(t *testing.T) {
	id := crearTenant(t, "it-campo-limite", "Límite", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	// Se llenan 30 campos directamente: lo que se prueba es el rechazo del número 31.
	for i := range 30 {
		if _, err := bdMigracion.ExecContext(ctx,
			"INSERT INTO campos_personalizados (tenant_id, clave, etiqueta, tipo) VALUES (?, CONCAT('c', ?), 'Campo', 'texto')",
			id, i); err != nil {
			t.Fatal(err)
		}
	}
	_, err := tenants.NuevoRepositorio(bdApp).CrearCampo(ctx, id, actorDePrueba,
		tenants.Campo{Clave: "uno_mas", Etiqueta: "Uno más", Tipo: "texto"})
	exigirCodigo(t, err, "CAMPO_LIMITE_ALCANZADO")
}

func TestSPAuditoriaRegistraYAislaTenants(t *testing.T) {
	idAcme := crearTenant(t, "it-aud-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-aud-globex", "Globex", tenants.EstadoActivo)
	repositorio := tenants.NuevoRepositorio(bdApp)
	bitacora := auditoria.NuevoRepositorio(bdApp)
	ctx, cancelar := contexto()
	defer cancelar()

	quien := auditoria.Actor{UsuarioID: 42, IP: "198.51.100.7", Solicitud: "sol-123"}
	if err := repositorio.ActualizarIdentidad(ctx, idAcme, quien, tenants.Identidad{Nombre: "Acme Dos"}); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.ActualizarPreferencias(ctx, idAcme, quien,
		tenants.Preferencias{ZonaHoraria: "UTC", Idioma: "es"}); err != nil {
		t.Fatal(err)
	}
	// Un cambio rechazado no debe dejar rastro.
	_ = repositorio.ActualizarIdentidad(ctx, idAcme, quien, tenants.Identidad{Nombre: ""})

	registros, total, err := bitacora.Listar(ctx, idAcme, 1, 25)
	if err != nil || total != 2 || len(registros) != 2 {
		t.Fatalf("bitácora de acme: %d registros, total %d, %v", len(registros), total, err)
	}
	ultimo := registros[0]
	if ultimo.Accion != "preferencias.actualizar" || ultimo.ActorID != 42 || ultimo.IP != "198.51.100.7" ||
		!strings.Contains(ultimo.Detalle, `"UTC"`) || !strings.Contains(ultimo.Detalle, `"America/Lima"`) {
		t.Fatalf("registro inesperado: %+v", ultimo)
	}
	if registros[1].Accion != "tenant.identidad.actualizar" || !strings.Contains(registros[1].Detalle, "Acme Dos") {
		t.Fatalf("registro inesperado: %+v", registros[1])
	}

	pagina, total, err := bitacora.Listar(ctx, idAcme, 2, 1)
	if err != nil || total != 2 || len(pagina) != 1 || pagina[0].Accion != "tenant.identidad.actualizar" {
		t.Fatalf("paginación de bitácora: %+v, %d, %v", pagina, total, err)
	}
	ajenos, total, err := bitacora.Listar(ctx, idGlobex, 1, 25)
	if err != nil || total != 0 || len(ajenos) != 0 {
		t.Fatalf("globex no debe ver la bitácora de acme: %+v", ajenos)
	}
}
