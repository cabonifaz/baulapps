package integracion

import (
	"errors"
	"testing"

	"github.com/cabonifaz/baulapps/internal/acceso"
	"github.com/cabonifaz/baulapps/internal/auditoria"
	"github.com/cabonifaz/baulapps/internal/middleware"
	"github.com/cabonifaz/baulapps/internal/tenants"
	"github.com/cabonifaz/baulapps/internal/usuarios"
)

func actorCon(usuarioID int64) auditoria.Actor {
	return auditoria.Actor{UsuarioID: usuarioID, IP: "192.0.2.10", Solicitud: "prueba"}
}

func TestUsuariosAltaYValidaciones(t *testing.T) {
	idAcme := crearTenant(t, "it-usu-acme", "Acme", tenants.EstadoActivo)
	idGlobex := crearTenant(t, "it-usu-globex", "Globex", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := usuarios.NuevoRepositorio(bdApp)

	id, err := repositorio.Crear(ctx, idAcme, actorDePrueba, usuarios.Usuario{Correo: "  Ana@Acme.Test ", Nombre: " Ana Pérez ", Rol: middleware.RolUsuario})
	if err != nil {
		t.Fatal(err)
	}
	ana, err := repositorio.Obtener(ctx, idAcme, id)
	if err != nil || ana.Correo != "ana@acme.test" || ana.Nombre != "Ana Pérez" || !ana.Activo() || ana.TieneClave || ana.MFAActivo {
		t.Fatalf("usuario creado: %+v, %v", ana, err)
	}

	rechazos := []struct {
		nombre  string
		usuario usuarios.Usuario
		codigo  string
	}{
		{"correo repetido en el tenant", usuarios.Usuario{Correo: "ANA@acme.test", Nombre: "Otra Ana", Rol: middleware.RolUsuario}, "USUARIO_CORREO_DUPLICADO"},
		{"correo sin arroba", usuarios.Usuario{Correo: "ana.acme.test", Nombre: "Ana", Rol: middleware.RolUsuario}, "USUARIO_CORREO_INVALIDO"},
		{"correo con espacios", usuarios.Usuario{Correo: "ana perez@acme.test", Nombre: "Ana", Rol: middleware.RolUsuario}, "USUARIO_CORREO_INVALIDO"},
		{"nombre muy corto", usuarios.Usuario{Correo: "b@acme.test", Nombre: "B", Rol: middleware.RolUsuario}, "USUARIO_NOMBRE_INVALIDO"},
		{"rol inventado", usuarios.Usuario{Correo: "b@acme.test", Nombre: "Beto", Rol: "dueño"}, "USUARIO_ROL_INVALIDO"},
		{"super administrador fuera de la plataforma", usuarios.Usuario{Correo: "b@acme.test", Nombre: "Beto", Rol: middleware.RolSuperAdmin}, "NO_AUTORIZADO"},
	}
	for _, rechazo := range rechazos {
		_, err := repositorio.Crear(ctx, idAcme, actorDePrueba, rechazo.usuario)
		t.Run(rechazo.nombre, func(t *testing.T) { exigirCodigo(t, err, rechazo.codigo) })
	}
	_, err = repositorio.Crear(ctx, 999999, actorDePrueba, usuarios.Usuario{Correo: "x@acme.test", Nombre: "Nadie", Rol: middleware.RolUsuario})
	exigirCodigo(t, err, "TENANT_NO_ENCONTRADO")

	// El mismo correo puede existir en otro tenant: son personas distintas.
	idEnGlobex, err := repositorio.Crear(ctx, idGlobex, actorDePrueba, usuarios.Usuario{Correo: "ana@acme.test", Nombre: "Ana de Globex", Rol: middleware.RolAdminTenant})
	if err != nil {
		t.Fatalf("mismo correo en otro tenant: %v", err)
	}

	t.Run("aislamiento entre tenants", func(t *testing.T) {
		if _, err := repositorio.Obtener(ctx, idGlobex, id); !errors.Is(err, usuarios.ErrNoEncontrado) {
			t.Fatalf("Globex no debe ver a la usuaria de Acme: %v", err)
		}
		lista, total, err := repositorio.Listar(ctx, idGlobex, "", 1, 25)
		if err != nil || total != 1 || lista[0].ID != idEnGlobex {
			t.Fatalf("listado de Globex: %+v, total %d, %v", lista, total, err)
		}
		ajena := usuarios.Usuario{ID: id, Nombre: "Tomada", Rol: middleware.RolAdminTenant, Estado: usuarios.EstadoActivo}
		exigirCodigo(t, repositorio.Actualizar(ctx, idGlobex, actorDePrueba, ajena), "USUARIO_NO_ENCONTRADO")
		repoAcceso := acceso.NuevoRepositorio(bdApp)
		_, hash := acceso.NuevoCodigo()
		exigirCodigo(t, repoAcceso.CrearCodigo(ctx, idGlobex, actorDePrueba, id, hash), "USUARIO_NO_ENCONTRADO")
		exigirCodigo(t, repoAcceso.RestablecerMFA(ctx, idGlobex, actorDePrueba, id), "USUARIO_NO_ENCONTRADO")
		if sinCambios, _ := repositorio.Obtener(ctx, idAcme, id); sinCambios.Nombre != "Ana Pérez" {
			t.Fatalf("otro tenant modificó a la usuaria: %+v", sinCambios)
		}
	})

	t.Run("búsqueda y paginación", func(t *testing.T) {
		for _, correo := range []string{"beto@acme.test", "carla@acme.test"} {
			crearUsuario(t, idAcme, correo, middleware.RolUsuario, "")
		}
		lista, total, err := repositorio.Listar(ctx, idAcme, "carla", 1, 25)
		if err != nil || total != 1 || lista[0].Correo != "carla@acme.test" {
			t.Fatalf("búsqueda: %+v, total %d, %v", lista, total, err)
		}
		pagina, total, err := repositorio.Listar(ctx, idAcme, "", 2, 2)
		if err != nil || total != 3 || len(pagina) != 1 {
			t.Fatalf("segunda página: %d filas, total %d, %v", len(pagina), total, err)
		}
	})
}

func TestUsuariosCamposPersonalizados(t *testing.T) {
	idAcme := crearTenant(t, "it-usc-acme", "Acme", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repoTenants := tenants.NuevoRepositorio(bdApp)
	for _, campo := range []tenants.Campo{
		{Clave: "area", Etiqueta: "Área", Tipo: "lista", Opciones: []string{"Ventas", "Soporte"}, Obligatorio: true, Activo: true},
		{Clave: "ingreso", Etiqueta: "Fecha de ingreso", Tipo: "fecha", Activo: true},
		{Clave: "anexo", Etiqueta: "Anexo", Tipo: "numero", Activo: true},
	} {
		if _, err := repoTenants.CrearCampo(ctx, idAcme, actorDePrueba, campo); err != nil {
			t.Fatalf("crear campo %s: %v", campo.Clave, err)
		}
	}
	repositorio := usuarios.NuevoRepositorio(bdApp)
	nuevo := func(correo string, campos map[string]string) usuarios.Usuario {
		return usuarios.Usuario{Correo: correo, Nombre: "Persona", Rol: middleware.RolUsuario, Campos: campos}
	}

	rechazos := []struct {
		nombre string
		campos map[string]string
		codigo string
	}{
		{"falta el obligatorio", map[string]string{"anexo": "12"}, "USUARIO_CAMPO_OBLIGATORIO"},
		{"opción fuera de la lista", map[string]string{"area": "Gerencia"}, "USUARIO_CAMPO_INVALIDO"},
		{"fecha imposible", map[string]string{"area": "Ventas", "ingreso": "2026-02-31"}, "USUARIO_CAMPO_INVALIDO"},
		{"número con letras", map[string]string{"area": "Ventas", "anexo": "doce"}, "USUARIO_CAMPO_INVALIDO"},
	}
	for _, rechazo := range rechazos {
		_, err := repositorio.Crear(ctx, idAcme, actorDePrueba, nuevo("x@acme.test", rechazo.campos))
		t.Run(rechazo.nombre, func(t *testing.T) { exigirCodigo(t, err, rechazo.codigo) })
	}
	if _, total, _ := repositorio.Listar(ctx, idAcme, "", 1, 25); total != 0 {
		t.Fatalf("un alta rechazada no debe dejar al usuario creado (total %d)", total)
	}

	id, err := repositorio.Crear(ctx, idAcme, actorDePrueba, nuevo("ana@acme.test",
		map[string]string{"area": "Ventas", "ingreso": "2026-03-01", "anexo": "104", "desconocido": "se ignora"}))
	if err != nil {
		t.Fatal(err)
	}
	ana, err := repositorio.Obtener(ctx, idAcme, id)
	if err != nil || len(ana.Campos) != 3 || ana.Campos["area"] != "Ventas" || ana.Campos["ingreso"] != "2026-03-01" || ana.Campos["anexo"] != "104" {
		t.Fatalf("campos guardados: %+v, %v", ana.Campos, err)
	}

	ana.Campos = map[string]string{"area": "Soporte"}
	if err := repositorio.Actualizar(ctx, idAcme, actorDePrueba, ana); err != nil {
		t.Fatal(err)
	}
	if ana, _ = repositorio.Obtener(ctx, idAcme, id); len(ana.Campos) != 1 || ana.Campos["area"] != "Soporte" {
		t.Fatalf("campos tras actualizar: %+v", ana.Campos)
	}
}

func TestUsuariosReglasDeAdministracion(t *testing.T) {
	idAcme := crearTenant(t, "it-usr-acme", "Acme", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := usuarios.NuevoRepositorio(bdApp)
	idAdmin := crearUsuario(t, idAcme, "admin@acme.test", middleware.RolAdminTenant, "")
	idAna := crearUsuario(t, idAcme, "ana@acme.test", middleware.RolUsuario, "")
	admin, _ := repositorio.Obtener(ctx, idAcme, idAdmin)

	degradado := admin
	degradado.Rol = middleware.RolUsuario
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAdmin), degradado), "USUARIO_NO_PUEDE_DEGRADARSE")
	inactivo := admin
	inactivo.Estado = usuarios.EstadoInactivo
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAdmin), inactivo), "USUARIO_NO_PUEDE_DEGRADARSE")
	// Aunque lo intente otra persona, el tenant no puede quedarse sin administrador.
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAna), degradado), "USUARIO_ULTIMO_ADMINISTRADOR")
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAna), inactivo), "USUARIO_ULTIMO_ADMINISTRADOR")

	sinEstado := admin
	sinEstado.Estado = "eliminado"
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAna), sinEstado), "USUARIO_ESTADO_INVALIDO")
	aSuper := admin
	aSuper.Rol = middleware.RolSuperAdmin
	exigirCodigo(t, repositorio.Actualizar(ctx, idAcme, actorCon(idAna), aSuper), "NO_AUTORIZADO")

	// Con un segundo administrador, el primero sí puede ser degradado, y sus sesiones se cierran.
	definirClave(t, idAcme, idAdmin, "admin@acme.test", claveDePrueba)
	repoAcceso := acceso.NuevoRepositorio(bdApp)
	_, idHash := acceso.NuevaSesion()
	if _, err := repoAcceso.CrearSesion(ctx, idAcme, idAdmin, actorDePrueba, idHash, "prueba"); err != nil {
		t.Fatal(err)
	}
	ana, _ := repositorio.Obtener(ctx, idAcme, idAna)
	ana.Rol = middleware.RolAdminTenant
	if err := repositorio.Actualizar(ctx, idAcme, actorCon(idAdmin), ana); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.Actualizar(ctx, idAcme, actorCon(idAna), degradado); err != nil {
		t.Fatalf("con otro administrador activo debe poder degradarse: %v", err)
	}
	if _, vigente, _ := repoAcceso.Sesion(ctx, idAcme, idHash); vigente {
		t.Fatal("al cambiar el rol deben cerrarse las sesiones del usuario")
	}
	eventos, _, err := repoAcceso.Eventos(ctx, idAcme, 1, 50)
	if err != nil || !hayEvento(eventos, "rol_cambiado", "admin@acme.test") {
		t.Fatalf("el cambio de rol debe quedar como evento de seguridad: %+v, %v", eventos, err)
	}
}

func hayEvento(eventos []acceso.Evento, evento, correo string) bool {
	for _, e := range eventos {
		if e.Evento == evento && e.Correo == correo {
			return true
		}
	}
	return false
}

func TestSuperAdministradorEstaProtegido(t *testing.T) {
	ctx, cancelar := contexto()
	defer cancelar()
	limpiar := func() {
		ctx, cancelar := contexto()
		defer cancelar()
		for _, tabla := range []string{"sesiones", "codigos_acceso", "usuario_mfa", "eventos_seguridad", "usuarios"} {
			if _, err := bdMigracion.ExecContext(ctx, "DELETE FROM "+tabla+" WHERE tenant_id = 1"); err != nil {
				t.Fatalf("limpiar %s de la plataforma: %v", tabla, err)
			}
		}
	}
	limpiar()
	t.Cleanup(limpiar)
	repositorio := usuarios.NuevoRepositorio(bdApp)
	repoAcceso := acceso.NuevoRepositorio(bdApp)
	_, hash := acceso.NuevoCodigo()

	_, err := repositorio.PrepararSuperAdmin(ctx, 5, "root@baul.test", "Root", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	idRoot, err := repositorio.PrepararSuperAdmin(ctx, tenants.IDPlataforma, "Root@Baul.Test", "Root", hash, acceso.MinutosCodigo)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := repositorio.Obtener(ctx, tenants.IDPlataforma, idRoot)
	if root.Rol != middleware.RolSuperAdmin || root.Correo != "root@baul.test" {
		t.Fatalf("super administrador: %+v", root)
	}
	_, err = repositorio.PrepararSuperAdmin(ctx, tenants.IDPlataforma, "otro@baul.test", "Otro", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "SUPER_ADMIN_YA_EXISTE")
	if mismo, err := repositorio.PrepararSuperAdmin(ctx, tenants.IDPlataforma, "root@baul.test", "", hash, acceso.MinutosCodigo); err != nil || mismo != idRoot {
		t.Fatalf("repetir el comando con el mismo correo renueva el código: %d, %v", mismo, err)
	}

	// Un administrador común del tenant plataforma no puede apoderarse del super administrador.
	idAdmin, err := repositorio.Crear(ctx, tenants.IDPlataforma, actorCon(idRoot),
		usuarios.Usuario{Correo: "admin@baul.test", Nombre: "Admin común", Rol: middleware.RolAdminTenant})
	if err != nil {
		t.Fatal(err)
	}
	comun := actorCon(idAdmin)
	exigirCodigo(t, repoAcceso.CrearCodigo(ctx, tenants.IDPlataforma, comun, idRoot, hash), "NO_AUTORIZADO")
	exigirCodigo(t, repoAcceso.RestablecerMFA(ctx, tenants.IDPlataforma, comun, idRoot), "NO_AUTORIZADO")
	root.Estado = usuarios.EstadoInactivo
	exigirCodigo(t, repositorio.Actualizar(ctx, tenants.IDPlataforma, comun, root), "NO_AUTORIZADO")
	_, err = repositorio.Crear(ctx, tenants.IDPlataforma, comun, usuarios.Usuario{Correo: "s2@baul.test", Nombre: "Colado", Rol: middleware.RolSuperAdmin})
	exigirCodigo(t, err, "NO_AUTORIZADO")
	admin, _ := repositorio.Obtener(ctx, tenants.IDPlataforma, idAdmin)
	admin.Rol = middleware.RolSuperAdmin
	exigirCodigo(t, repositorio.Actualizar(ctx, tenants.IDPlataforma, comun, admin), "NO_AUTORIZADO")

	// El super administrador sí puede nombrar a otro, pero no dejar la plataforma sin ninguno.
	if err := repositorio.Actualizar(ctx, tenants.IDPlataforma, actorCon(idRoot), admin); err != nil {
		t.Fatalf("un super administrador nombra a otro: %v", err)
	}
	if err := repositorio.Actualizar(ctx, tenants.IDPlataforma, actorCon(idAdmin), root); err != nil {
		t.Fatalf("con otro super administrador activo, el primero puede desactivarse: %v", err)
	}
	admin.Rol = middleware.RolAdminTenant
	exigirCodigo(t, repositorio.Actualizar(ctx, tenants.IDPlataforma, actorCon(idRoot), admin), "NO_AUTORIZADO")
}

func TestAdministradorDeTenantLoCreaLaPlataforma(t *testing.T) {
	idAcme := crearTenant(t, "it-adm-acme", "Acme", tenants.EstadoActivo)
	ctx, cancelar := contexto()
	defer cancelar()
	repositorio := usuarios.NuevoRepositorio(bdApp)
	codigo, hash := acceso.NuevoCodigo()

	_, err := repositorio.CrearAdministradorDeTenant(ctx, idAcme, actorDePrueba, idAcme, "jefe@acme.test", "Jefa", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "NO_AUTORIZADO")
	_, err = repositorio.CrearAdministradorDeTenant(ctx, tenants.IDPlataforma, actorDePrueba, tenants.IDPlataforma, "jefe@acme.test", "Jefa", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "TENANT_NO_ENCONTRADO")
	_, err = repositorio.CrearAdministradorDeTenant(ctx, tenants.IDPlataforma, actorDePrueba, 999999, "jefe@acme.test", "Jefa", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "TENANT_NO_ENCONTRADO")

	id, err := repositorio.CrearAdministradorDeTenant(ctx, tenants.IDPlataforma, actorDePrueba, idAcme, "jefe@acme.test", "Jefa", hash, acceso.MinutosCodigo)
	if err != nil {
		t.Fatal(err)
	}
	jefa, err := repositorio.Obtener(ctx, idAcme, id)
	if err != nil || jefa.Rol != middleware.RolAdminTenant || jefa.TieneClave {
		t.Fatalf("administradora creada: %+v, %v", jefa, err)
	}
	_, err = repositorio.CrearAdministradorDeTenant(ctx, tenants.IDPlataforma, actorDePrueba, idAcme, "jefe@acme.test", "Jefa", hash, acceso.MinutosCodigo)
	exigirCodigo(t, err, "USUARIO_CORREO_DUPLICADO")

	clave, _ := acceso.HashClave(claveDePrueba)
	if err := acceso.NuevoRepositorio(bdApp).ConsumirCodigo(ctx, idAcme, actorDePrueba, "jefe@acme.test", acceso.HashCodigo(codigo), clave); err != nil {
		t.Fatalf("la administradora define su contraseña con el código: %v", err)
	}
}
