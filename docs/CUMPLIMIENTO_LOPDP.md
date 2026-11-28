# Cumplimiento LOPDP y ciberseguridad — Sentinel Analytics EC

> Documento técnico de trabajo. **No es asesoría legal, no es una certificación y
> no sustituye al Delegado de Protección de Datos (DPD) ni la revisión de un
> abogado.** Las citas se contrastaron con fuentes oficiales; cualquier cambio
> normativo posterior debe revalidarse.
>
> Última revisión: 2026-11-14 (inventario de datos ampliado con los bloqueos de UFW, ADR-015).

## 1. Fuentes oficiales

| Fuente | Uso en este documento | Enlace |
|---|---|---|
| LOPDP — Ley Orgánica de Protección de Datos Personales (RO Suplemento 459, 26-may-2021) | Derechos, bases legales, obligaciones, brechas, DPD, régimen sancionador | <https://www.gob.ec/sites/default/files/regulations/2025-01/01%20Ley%20Org%C3%A1nica%20de%20Protecci%C3%B3n%20de%20Datos%20Personales.pdf> |
| Ley Orgánica para el Fortalecimiento de la Ciberseguridad (RO Quinto Suplemento 290, 22-may-2026) | Prestadores de servicios digitales, infraestructura crítica, notificación e incidentes | <https://www.fielweb.com/App_Themes/InformacionInteres/a56c0b94-757d-4c47-9652-12b61ddfb043.pdf> |
| Resolución SPDP-SPD-2025-0028-R | Delegado de Protección de Datos: supuestos y obligaciones | <https://spdp.gob.ec/wp-content/uploads/2025/07/028-R.pdf> |
| SISPDP v2.0 | Registro de DPD, apoderado especial, notificación de vulneraciones y denuncias | <https://servicios.spdp.gob.ec/menu> |

Fuentes secundarias consultadas solo como contexto, **no como norma**:

- CVS, “LOPDP: guía para empresas” (2025): contiene errores sobre multas de hasta
  4% y reduce la notificación a 5 días sin distinguir los plazos 2/5/3.
- StatusEC, “Guía LOPDP 2026”: atribuye el RAT al Art. 42; el Art. 42 regula la
  Evaluación de Impacto, no el RAT.

## 2. Aplicabilidad a Sentinel Analytics EC

### 2.1 Rol LOPDP

Sentinel Analytics EC procesa datos de autenticación (IP, usuario, timestamp y
geolocalización derivada) y, desde ADR-015, los bloqueos del cortafuegos UFW del
servidor monitoreado (IP de origen, puerto y protocolo de destino, y la línea cruda,
que incluye las direcciones MAC de la trama) **en nombre de la PYME cliente**. En ese escenario
actúa como **Encargado del Tratamiento** conforme a la definición del Art. 4 de
la LOPDP; la PYME es la **Responsable del Tratamiento**.

Matiz importante: si Sentinel reutiliza esos datos para fines propios no
instruidos por el cliente (por ejemplo, analítica de producto o marketing),
podría asumir también la condición de responsable respecto de ese tratamiento.
La delimitación debe quedar en el contrato de encargo.

### 2.2 DPD

Sentinel **no está obligada automáticamente** a designar DPD. Debe evaluar el
Art. 48 de la LOPDP y los supuestos de la Resolución SPDP-SPD-2025-0028-R. El
sector público tiene obligación; en el sector privado la designación depende de
los supuestos de la resolución (por ejemplo, tratamiento a gran escala o
categorías sensibles, según el texto aplicable).

### 2.3 Ciberseguridad

Si Sentinel presta “seguridad de datos y sistemas” como servicio, es probable
que califique como **Prestador de Servicios Digitales (PSD)** por el Art. 5.q de
la Ley Orgánica para el Fortalecimiento de la Ciberseguridad. Como PSD debe
cumplir el Art. 20-I en su esfera de control.

No debe afirmarse que Sentinel es “infraestructura crítica digital” sin
verificar el Catálogo Nacional. Esa calificación activa obligaciones adicionales
(Art. 20-K) y no se presume por ofrecer un servicio de seguridad.

## 3. Matriz LOPDP

| Obligación | Base | Sujeto | Evidencia en Sentinel | Estado |
|---|---|---|---|---|
| Base legal y licitud | Art. 9 | Responsable; el Encargado ejecuta la instrucción | Interés legítimo declarado para seguridad y minimización | Parcial |
| Minimización y finalidad | Arts. 9 y 47 | Ambos | Metadatos de autenticación y de bloqueos UFW; no contraseñas. `raw_line` de UFW conserva el campo `MAC=` | Parcial: valorar recortar `MAC=` en el parser |
| Registro interno de actividades (RAT) | Art. 47 (responsabilidad proactiva) | Responsable; el Encargado colabora | RAT imprimible en la pestaña LOPDP | Parcial: borrador técnico |
| Registro Nacional de Protección de Datos | Art. 51 | Responsable | No evidenciado en el repositorio | No evidenciado |
| Evaluación de Impacto (EIPD) | Art. 42 | Responsable, con apoyo del Encargado | No evidenciada | No evidenciada; evaluar alto riesgo |
| Notificación de brecha al responsable | Arts. 43 y 46 | Encargado | No hay procedimiento formal en el repo | No evidenciado |
| Notificación a SPDP y ARCOTEL | Art. 43 | Responsable | Fuera del alcance operativo de Sentinel | Responsabilidad del cliente |
| Comunicación al titular | Art. 46 | Responsable | Fuera del alcance operativo de Sentinel | Responsabilidad del cliente |
| Designación de DPD | Art. 48 y Res. 028-R | Responsable | No evidenciado | Evaluar caso a caso |
| Contrato de encargo / DPA | Art. 47 | Responsable y Encargado | No evidenciado en el repositorio | Pendiente |
| Medidas de seguridad | Art. 47 | Ambos | TLS, Basic Auth, Bearer, rate limit, Origin allowlist | Implementado a nivel técnico |
| Retención y supresión | Art. 47 | Ambos | Política de 90 días; sin TTL; purga manual | Parcial |
| Atención de derechos | Arts. 12-21 | Responsable; el Encargado canaliza | No hay flujo formal documentado | No evidenciado |

### 3.1 Aclaración sobre el Art. 42

El **Art. 42** de la LOPDP regula la **Evaluación de Impacto en Protección de
Datos Personales**. No define al Encargado ni crea el RAT.

- La definición de **Encargado del Tratamiento** está en el **Art. 4**.
- Las obligaciones del Encargado están en el **Art. 47**.
- El **RAT** es un instrumento interno de responsabilidad proactiva; la LOPDP no
  lo desarrolla con ese nombre en un artículo único.
- El **Registro Nacional** es el **Art. 51** y corresponde al responsable.

### 3.2 Plazos de brecha

| Comunicación | Plazo máximo | Base |
|---|---:|---|
| Encargado → Responsable | 2 días | Arts. 43 y 46 |
| Responsable → SPDP y ARCOTEL | 5 días | Art. 43 |
| Responsable → Titular, si hay riesgo | 3 días | Art. 46 |

No debe presentarse “5 días” como el único plazo: el Encargado tiene 2 días y la
comunicación al titular tiene 3.

### 3.3 Sanciones LOPDP

Para infracciones graves del sector privado, el marco prevé rangos de
**0,1% a 0,7%** y de **0,7% a 1%** de la facturación, con un máximo de **1%**.
No existe una multa general de “hasta 4%” en la LOPDP. Cualquier afirmación de
4% debe eliminarse o atribuirse a otra norma, con verificación previa.

## 4. Matriz de ciberseguridad

| Obligación / riesgo | Base | Aplicación a Sentinel | Estado |
|---|---|---|---|
| Gestión de riesgos y políticas de seguridad | Art. 20-I | Si califica como PSD | Parcial: controles técnicos, sin ISMS formal |
| Seguridad y privacidad desde el diseño | Art. 20-I | Si califica como PSD | Parcial |
| Protección de datos personales | Art. 20-I | Si califica como PSD | Parcial; ver matriz LOPDP |
| Sistema de gestión de seguridad de la información | Art. 20-I | Si califica como PSD | No evidenciado |
| Notificación a clientes afectados | Art. 20-I | Si califica como PSD | No evidenciado |
| Cooperación con la autoridad | Art. 20-I | Si califica como PSD | No evidenciado |
| Punto de contacto de seguridad | Art. 20-I | Si califica como PSD | No evidenciado |
| Notificación de incidentes en 72 horas | Art. 20-G | Solo entidades públicas y operadores de infraestructura crítica digital | No aplica automaticamente a todo PSD |
| Obligaciones de infraestructura crítica | Art. 20-K | Solo si el Catálogo Nacional lo determina | No verificado |
| Régimen sancionador | Arts. 20-Q a 20-U | Sujetos y supuestos tasados | Informativo |

La Ley de Ciberseguridad no convierte a todo PSD en infraestructura crítica ni
le impone el plazo de 72 horas. Esa confusión debe evitarse en la UI, la
documentación y el discurso comercial.

### 4.1 Transición sancionadora

El régimen sancionador de ciberseguridad tiene aplicación diferenciada. Para
sectores sin regulador especializado, el plazo de implementación es de al menos
**24 meses** desde la expedición de la normativa técnica básica. No debe
afirmarse que las multas son exigibles de inmediato para toda PYME.

## 5. Evidencia técnica disponible

| Control | Evidencia | Límite |
|---|---|---|
| Cifrado en tránsito | nginx TLS | Certificado local en laboratorio |
| Autenticación de acceso | Basic Auth en nginx | MFA no implementado |
| Autenticación de API | Bearer inyectado por nginx | No hay OAuth |
| Límite de tasa | nginx `limit_req` | Configuración por instancia |
| Origen WebSocket | Allowlist `SENTINEL_ALLOWED_ORIGINS` | No acepta comodines |
| Minimización | Sin contraseñas; IP privada no geolocalizada | Persisten IP y usuario |
| Retención | Política de 90 días | Sin TTL; purga manual |
| Aislamiento | Una instancia/DB por cliente | Requiere disciplina operativa |
| RAT | Vista imprimible | Borrador técnico, no certificación |

## 6. Brechas y acciones recomendadas

1. **Contrato de encargo (DPA).** Formalizar instrucciones, finalidad,
   subencargados, medidas, brechas, auditoría y devolución/supresión.
2. **Procedimiento de brechas.** Runbook con detección, contención, evaluación,
   notificación 2/5/3 y registro de evidencia.
3. **Retención efectiva.** Implementar TTL o job de purga verificable; hoy los 90
   días son solo política.
4. **Registro Nacional y DPD.** Confirmar con el cliente si debe registrar el
   tratamiento o designar DPD; Sentinel no debe asumirlo sin contrato.
5. **EIPD.** Evaluar si el monitoreo de autenticación a escala o con
   geolocalización requiere EIPD.
6. **ISMS y vulnerabilidades.** Documentar políticas, gestión de parches,
   revisiones y respuesta a incidentes si Sentinel califica como PSD.
7. **Punto de contacto y notificación a clientes.** Definir canal y plantilla.
8. **Capacitación y confidencialidad.** Acuerdos del personal con acceso a datos.

## 7. Afirmaciones prohibidas

No usar estas frases sin una revisión legal específica:

- “Cumplimiento LOPDP certificado” o “100% conforme”.
- “DPD obligatorio para toda PYME”.
- “Multas de hasta 4%” como si provinieran de la LOPDP.
- “El RAT está en el Art. 42”.
- “Toda brecha se notifica en 5 días”.
- “Todo PSD tiene 72 horas para notificar”.
- “Sentinel es infraestructura crítica digital” sin catálogo.
- “El RAT sustituye el Registro Nacional del Art. 51”.

## 8. Uso por el subagente de cumplimiento

El subagente `cumplimiento-regulatorio` debe:

1. Leer este documento, `AGENTS.md` (sección «Seguridad y LOPDP») y la pestaña
   `LopdpTab.tsx`.
2. Distinguir siempre **encargado** y **responsable**, y **PSD** e
   **infraestructura crítica**.
3. Citar artículo y fuente oficial; si no hay evidencia en el repositorio,
   escribir “no evidenciado”.
4. Separar obligación legal, control técnico y prueba documental.
5. Cerrar con “requiere revisión legal” cuando emita una conclusión de
   aplicabilidad.
6. No editar archivos ni ejecutar comandos: es un rol de solo lectura.
