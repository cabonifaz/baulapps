-- El tenant decide si su baúl oculta las apps donde la persona no tiene acceso.
ALTER TABLE tenant_preferencias
  ADD COLUMN ocultar_apps_sin_acceso TINYINT(1) NOT NULL DEFAULT 0 AFTER idioma;
