interface ResultChipProps {
  result: string;
}

const resultStyles: Record<string, { label: string; color: string }> = {
  success: { label: 'Éxito', color: '#22C55E' },
  fail: { label: 'Fallo', color: '#FF4444' },
  blocked: { label: 'Bloqueado', color: '#A855F7' },
  unknown: { label: 'Desconocido', color: '#9FB0D0' },
};

export function ResultChip({ result }: ResultChipProps) {
  const style = resultStyles[result] ?? resultStyles.unknown;

  return (
    <span
      className="inline-flex rounded-chip px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide"
      style={{
        color: style.color,
        backgroundColor: `${style.color}1F`,
      }}
    >
      {style.label}
    </span>
  );
}
