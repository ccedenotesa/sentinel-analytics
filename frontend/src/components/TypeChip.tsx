interface TypeChipProps {
  type: string;
}

const typeStyles: Record<string, string> = {
  ssh: '#33B1E5',
  sudo: '#F5C542',
  su: '#FF8C00',
  firewall: '#A855F7',
  unknown: '#5F6F94',
};

export function TypeChip({ type }: TypeChipProps) {
  const color = typeStyles[type] ?? typeStyles.unknown;

  return (
    <span
      className="inline-flex rounded-chip border px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide"
      style={{
        color,
        borderColor: `${color}66`,
        backgroundColor: `${color}1F`,
      }}
    >
      {type}
    </span>
  );
}
