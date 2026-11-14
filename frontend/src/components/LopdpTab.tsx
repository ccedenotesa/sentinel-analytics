import type { LucideIcon } from 'lucide-react';
import {
  AlertTriangle,
  CheckCircle2,
  Database,
  FileText,
  Info,
  Lock,
  Network,
  Printer,
  Scale,
  ShieldCheck,
} from 'lucide-react';
import { Panel } from './Panel';

interface DataRow {
  data: string;
  purpose: string;
  legal: string;
}

const dataRows: DataRow[] = [
  {
    data: 'IP de origen',
    purpose: 'Identificar el origen de intentos fallidos y aplicar contención temprana.',
    legal: 'Art. 9 LOPDP · interés legítimo en ciberseguridad',
  },
  {
    data: 'Nombre de usuario',
    purpose: 'Detectar fuerza bruta, usuarios inexistentes y accesos fuera de horario.',
    legal: 'Art. 9 LOPDP · seguridad del servicio',
  },
  {
    data: 'Timestamp',
    purpose: 'Correlacionar eventos, calcular ventanas de ataque y sustentar alertas.',
    legal: 'Art. 9 LOPDP · interés legítimo y trazabilidad',
  },
  {
    data: 'País / ciudad',
    purpose: 'Contextualizar el riesgo geográfico de conexiones desde IP pública.',
    legal: 'Art. 9 LOPDP · minimización de datos',
  },
];

interface RatRow {
  field: string;
  value: string;
}

const ratRows: RatRow[] = [
  {
    field: 'Actividad de tratamiento',
    value: 'Monitoreo defensivo de autenticación SSH, sudo y su, y de bloqueos del cortafuegos UFW, en servidores de la PYME.',
  },
  {
    field: 'Finalidad',
    value:
      'Detectar fuerza bruta, accesos anómalos, eventos fuera de horario y escaneos de puertos; generar alertas y evidencia forense.',
  },
  {
    field: 'Categorías de datos',
    value:
      'Identificadores técnicos: IP de origen, usuario del sistema, timestamp, resultado del intento, puerto y protocolo bloqueados, país/ciudad aproximada y línea cruda del log (en los bloqueos de UFW incluye direcciones MAC).',
  },
  {
    field: 'Base legal',
    value:
      'Art. 9 LOPDP: interés legítimo en seguridad de la información. Requiere validación del responsable del tratamiento.',
  },
  {
    field: 'Titulares',
    value: 'Usuarios administrativos y cuentas de servicio presentes en los logs de autenticación, y titulares de las IP cuyas conexiones bloquea el cortafuegos.',
  },
  {
    field: 'Destinatarios',
    value:
      'No se comparten datos con terceros. La geolocalización se resuelve localmente con MaxMind; las IPs privadas no se geolocalizan.',
  },
  {
    field: 'Transferencias internacionales',
    value:
      'No se realizan transferencias internacionales desde la instancia desplegada. Verificar el proveedor de hosting de la PYME.',
  },
  {
    field: 'Plazo de conservación',
    value:
      'Política configurada: 90 días. No existe TTL automático; la purga es manual, con backup previo y procedimiento documentado.',
  },
  {
    field: 'Medidas de seguridad',
    value:
      'Minimización, descarte de contraseñas, aislamiento por instancia SQLite, TLS en el proxy, WebSocket seguro y acceso restringido al servidor.',
  },
  {
    field: 'Responsable / Encargado',
    value:
      'La PYME cliente actúa como responsable del tratamiento. El proveedor del despliegue actúa como encargado técnico.',
  },
  {
    field: 'Derechos de los titulares',
    value:
      'Acceso, rectificación, actualización, eliminación y oposición, ejercidos por el canal definido por el responsable.',
  },
];

interface Measure {
  title: string;
  description: string;
  Icon: LucideIcon;
}

const measures: Measure[] = [
  {
    title: 'Aislamiento por instancia',
    description: 'Cada despliegue usa su propia base SQLite local; no hay multi-tenant compartido.',
    Icon: Database,
  },
  {
    title: 'IPs privadas sin geolocalizar',
    description: 'Los rangos RFC1918 se marcan como red local y no se envían a servicios GeoIP.',
    Icon: Network,
  },
  {
    title: 'Sin almacenar contraseñas',
    description: 'El parser descarta las credenciales; solo persiste resultado y metadatos del intento.',
    Icon: Lock,
  },
  {
    title: 'Cifrado en tránsito',
    description: 'La interfaz se publica por HTTPS/TLS y el feed de alertas usa WebSocket seguro.',
    Icon: ShieldCheck,
  },
  {
    title: 'Minimización y límites',
    description:
      'La API limita la muestra de eventos y el feed WebSocket retiene un máximo de 100 alertas.',
    Icon: CheckCircle2,
  },
];

export function LopdpTab() {
  const handlePrint = () => window.print();

  return (
    <div className="space-y-4">
      <Panel
        title="Cumplimiento LOPDP"
        subtitle="Ley Orgánica de Protección de Datos Personales — Ecuador"
        actions={
          <button
            type="button"
            onClick={handlePrint}
            className="inline-flex items-center gap-1.5 rounded-chip border border-accent/40 bg-accent/10 px-2.5 py-1.5 text-[10px] font-semibold text-accent transition-colors hover:bg-accent/20"
          >
            <Printer className="h-3.5 w-3.5" aria-hidden="true" />
            Imprimir RAT
          </button>
        }
      >
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="flex items-start gap-3">
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-panel border border-accent/30 bg-accent/10">
              <Scale className="h-5 w-5 text-accent" aria-hidden="true" />
            </span>
            <div>
              <span className="inline-flex items-center rounded-chip border border-accent/40 bg-accent/10 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-accent">
                Encargado del Tratamiento · Arts. 4 y 47 LOPDP
              </span>
              <p className="mt-2 max-w-3xl text-xs leading-relaxed text-ink-soft">
                Sentinel Analytics EC procesa únicamente identificadores técnicos necesarios para
                seguridad defensiva en PYMES de e-commerce. El proveedor actúa como encargado del
                tratamiento; la PYME cliente conserva la titularidad de los datos.
              </p>
            </div>
          </div>

          <div className="shrink-0 rounded-chip border border-subtle bg-raised px-3 py-1.5 font-mono text-[10px] text-ink-muted">
            Última revisión · 2026
          </div>
        </div>
      </Panel>

      <div className="rat-print">
        <Panel
          title="Registro de Actividades de Tratamiento (RAT)"
          subtitle="Borrador técnico imprimible · no constituye certificación legal"
          actions={
            <span className="hidden font-mono text-[10px] text-ink-muted print:inline">
              LOPDP · Ecuador · 2026
            </span>
          }
          className="print:border-0 print:bg-white print:p-0 print:text-black"
        >
          <div className="mb-3 hidden print:block">
            <h2 className="text-lg font-bold text-black">Sentinel Analytics EC</h2>
            <p className="text-xs text-black">
              Registro de Actividades de Tratamiento · Documento de trabajo para revisión legal
            </p>
          </div>

          <div className="overflow-x-auto rounded-lg border border-subtle print:border-black">
            <table className="w-full min-w-[680px] border-collapse text-left text-xs print:min-w-0 print:text-[10px]">
              <thead>
                <tr className="bg-raised text-[10px] uppercase tracking-wider text-ink-muted print:bg-gray-200 print:text-black">
                  <th scope="col" className="w-[210px] px-3 py-2.5 font-semibold print:border print:border-black">
                    Campo
                  </th>
                  <th scope="col" className="px-3 py-2.5 font-semibold print:border print:border-black">
                    Detalle
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-subtle print:divide-black">
                {ratRows.map((row) => (
                  <tr key={row.field}>
                    <td className="px-3 py-2.5 align-top font-mono text-[10px] font-semibold text-ink print:border print:border-black print:text-black">
                      {row.field}
                    </td>
                    <td className="px-3 py-2.5 leading-relaxed text-ink-soft print:border print:border-black print:text-black">
                      {row.value}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <p className="mt-3 text-[10px] leading-relaxed text-ink-muted print:mt-2 print:text-black">
            Este RAT describe la configuración técnica observada. Es un instrumento interno y no
            sustituye el Registro Nacional del Art. 51 LOPDP, que corresponde al responsable. La
            base legal, los plazos y el canal de derechos deben validarse antes de producción.
          </p>
        </Panel>
      </div>

      <div className="grid grid-cols-1 gap-4 xl:grid-cols-5">
        <Panel
          title="Datos personales procesados"
          subtitle="Minimización aplicada: solo lo necesario para detectar y priorizar amenazas"
          className="xl:col-span-3"
        >
          <div className="overflow-x-auto rounded-lg border border-subtle">
            <table className="w-full min-w-[620px] border-collapse text-left text-xs">
              <thead>
                <tr className="bg-raised text-[10px] uppercase tracking-wider text-ink-muted">
                  <th scope="col" className="px-3 py-2.5 font-semibold">Dato</th>
                  <th scope="col" className="px-3 py-2.5 font-semibold">Finalidad</th>
                  <th scope="col" className="px-3 py-2.5 font-semibold">Base legal</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-subtle">
                {dataRows.map((row) => (
                  <tr key={row.data}>
                    <td className="px-3 py-3 font-mono text-[11px] font-semibold text-ink">
                      {row.data}
                    </td>
                    <td className="px-3 py-3 leading-relaxed text-ink-soft">{row.purpose}</td>
                    <td className="px-3 py-3 font-mono text-[10px] leading-relaxed text-accent">
                      {row.legal}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <p className="mt-3 text-[10px] leading-relaxed text-ink-muted">
            Las líneas crudas de <span className="font-mono">auth.log</span> se conservan como
            evidencia técnica. No se recopilan nombres, correos, documentos ni datos de pago.
          </p>
        </Panel>

        <Panel
          title="Medidas técnicas"
          subtitle="Controles implementados en el stack actual"
          className="xl:col-span-2"
        >
          <ul className="space-y-2.5">
            {measures.map((measure) => {
              const Icon = measure.Icon;
              return (
                <li key={measure.title} className="flex items-start gap-2.5">
                  <span className="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-sev-low/10 text-sev-low">
                    <Icon className="h-3.5 w-3.5" aria-hidden="true" />
                  </span>
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="text-[11px] font-semibold text-ink">{measure.title}</span>
                      <CheckCircle2 className="h-3 w-3 text-sev-low" aria-hidden="true" />
                    </div>
                    <p className="mt-0.5 text-[10px] leading-relaxed text-ink-muted">
                      {measure.description}
                    </p>
                  </div>
                </li>
              );
            })}
          </ul>
        </Panel>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div className="flex items-start gap-2.5 rounded-panel border border-sev-medium/40 bg-sev-medium/10 p-4">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-sev-medium" aria-hidden="true" />
          <div>
            <h3 className="text-xs font-semibold text-sev-medium">Retención y purga manual</h3>
            <p className="mt-1 text-[11px] leading-relaxed text-sev-medium">
              Política configurada: 90 días. No existe borrado automático (TTL). La purga se ejecuta
              con el backend detenido y backup previo; la interfaz no borra datos.
            </p>
            <p className="mt-2 text-[10px] leading-relaxed text-sev-medium/90">
              Procedimiento documentado en{' '}
              <span className="font-mono">docs/MANUAL_DESPLIEGUE_VM.md</span>.
            </p>
          </div>
        </div>

        <div className="flex items-start gap-2.5 rounded-panel border border-accent/40 bg-accent/10 p-4">
          <Info className="mt-0.5 h-4 w-4 shrink-0 text-accent" aria-hidden="true" />
          <div>
            <h3 className="text-xs font-semibold text-accent">Validación legal</h3>
            <p className="mt-1 text-[11px] leading-relaxed text-accent">
              Este RAT es un borrador técnico. Se recomienda validación con un oficial de protección
              de datos antes del primer cliente de producción. El Art. 42 regula la Evaluación de
              Impacto, no el RAT.
            </p>
            <p className="mt-2 inline-flex items-center gap-1 text-[10px] text-accent/90">
              <FileText className="h-3 w-3" aria-hidden="true" />
              Documento imprimible con window.print()
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
