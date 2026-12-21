interface Props {
  spriteKey?: string;
  state: "idle" | "hit" | "attack" | "defeat";
  size?: number;
}

export function MonsterSprite({ spriteKey = "arena", state, size = 156 }: Props) {
  const animClass =
    state === "hit"
      ? "anim-hit"
      : state === "attack"
        ? "anim-attack"
        : state === "defeat"
          ? "anim-defeat"
          : "anim-idle";

  return (
    <div className={`inline-flex items-center justify-center select-none ${animClass}`} style={{ width: size, height: size }}>
      <svg viewBox="0 0 160 160" className="w-full h-full drop-shadow-[0_12px_20px_rgba(0,0,0,0.45)]">
        {renderMonster(spriteKey)}
      </svg>
    </div>
  );
}

function renderMonster(key: string) {
  switch (key) {
    case "goblin":
      return (
        <g>
          {/* Pointy ears */}
          <polygon points="18,62 46,56 42,84" fill="#22c55e" stroke="#14532d" strokeWidth="3" />
          <polygon points="142,62 114,56 118,84" fill="#22c55e" stroke="#14532d" strokeWidth="3" />
          {/* Head/body */}
          <rect x="38" y="38" width="84" height="92" rx="36" fill="#16a34a" stroke="#14532d" strokeWidth="4" />
          {/* Eyes */}
          <circle cx="62" cy="74" r="11" fill="#fef08a" />
          <circle cx="98" cy="74" r="11" fill="#fef08a" />
          <circle cx="64" cy="74" r="5" fill="#111827" />
          <circle cx="96" cy="74" r="5" fill="#111827" />
          {/* Angry brows */}
          <path d="M50 58 L72 65 M110 58 L88 65" stroke="#14532d" strokeWidth="5" strokeLinecap="round" />
          {/* Fanged grin */}
          <path d="M56 102 Q80 116 104 102" fill="none" stroke="#14532d" strokeWidth="4" strokeLinecap="round" />
          <polygon points="64,104 70,114 75,105" fill="#fff" />
          <polygon points="85,105 90,114 96,104" fill="#fff" />
        </g>
      );
    case "slime":
      return (
        <g>
          <path d="M24 124 Q20 50 80 42 Q140 50 136 124 Q112 138 80 134 Q48 138 24 124 Z" fill="#06b6d4" stroke="#164e63" strokeWidth="4" />
          <ellipse cx="56" cy="64" rx="12" ry="6" fill="#a5f3fc" opacity="0.65" />
          <circle cx="62" cy="88" r="10" fill="#fff" />
          <circle cx="98" cy="88" r="10" fill="#fff" />
          <circle cx="64" cy="89" r="5" fill="#0f172a" />
          <circle cx="96" cy="89" r="5" fill="#0f172a" />
          <path d="M68 108 Q80 118 92 108" fill="none" stroke="#164e63" strokeWidth="4" strokeLinecap="round" />
        </g>
      );
    case "automaton":
      return (
        <g>
          <line x1="80" y1="16" x2="80" y2="36" stroke="#f59e0b" strokeWidth="5" />
          <circle cx="80" cy="14" r="8" fill="#ef4444" />
          <rect x="34" y="36" width="92" height="96" rx="16" fill="#475569" stroke="#f59e0b" strokeWidth="4" />
          <rect x="48" y="54" width="64" height="26" rx="6" fill="#0f172a" />
          <circle cx="66" cy="67" r="7" fill="#fbbf24" />
          <circle cx="94" cy="67" r="7" fill="#fbbf24" />
          <rect x="52" y="96" width="56" height="16" rx="4" fill="#1e293b" stroke="#f59e0b" strokeWidth="2" />
          <line x1="66" y1="96" x2="66" y2="112" stroke="#f59e0b" strokeWidth="2" />
          <line x1="80" y1="96" x2="80" y2="112" stroke="#f59e0b" strokeWidth="2" />
          <line x1="94" y1="96" x2="94" y2="112" stroke="#f59e0b" strokeWidth="2" />
        </g>
      );
    case "divisaur":
      return (
        <g>
          <polygon points="56,36 66,18 76,36" fill="#f97316" />
          <polygon points="84,36 94,18 104,36" fill="#f97316" />
          <rect x="34" y="36" width="92" height="94" rx="28" fill="#b45309" stroke="#451a03" strokeWidth="4" />
          <circle cx="62" cy="72" r="10" fill="#fde047" />
          <circle cx="98" cy="72" r="10" fill="#fde047" />
          <rect x="60" y="66" width="4" height="12" fill="#0f172a" />
          <rect x="96" y="66" width="4" height="12" fill="#0f172a" />
          <path d="M52 104 L62 96 L72 106 L80 96 L88 106 L98 96 L108 104" fill="none" stroke="#fff" strokeWidth="4" strokeLinejoin="round" />
        </g>
      );
    case "mummy":
      return (
        <g>
          <rect x="38" y="28" width="84" height="106" rx="34" fill="#e2e8f0" stroke="#64748b" strokeWidth="4" />
          <line x1="38" y1="54" x2="122" y2="48" stroke="#94a3b8" strokeWidth="5" />
          <line x1="38" y1="94" x2="122" y2="100" stroke="#94a3b8" strokeWidth="5" />
          <line x1="38" y1="114" x2="122" y2="110" stroke="#94a3b8" strokeWidth="5" />
          <rect x="46" y="60" width="68" height="24" rx="10" fill="#0f172a" />
          <circle cx="66" cy="72" r="6" fill="#38bdf8" />
          <circle cx="94" cy="72" r="6" fill="#38bdf8" />
        </g>
      );
    case "dragon":
      return (
        <g>
          <polygon points="36,44 20,16 56,36" fill="#f97316" stroke="#7c2d12" strokeWidth="3" />
          <polygon points="124,44 140,16 104,36" fill="#f97316" stroke="#7c2d12" strokeWidth="3" />
          <rect x="34" y="36" width="92" height="96" rx="30" fill="#dc2626" stroke="#7f1d1d" strokeWidth="4" />
          <polygon points="52,70 72,76 56,82" fill="#fde047" />
          <polygon points="108,70 88,76 104,82" fill="#fde047" />
          <path d="M56 104 Q80 120 104 104" fill="none" stroke="#fef08a" strokeWidth="4" strokeLinecap="round" />
          <circle cx="68" cy="92" r="3" fill="#450a0a" />
          <circle cx="92" cy="92" r="3" fill="#450a0a" />
        </g>
      );
    case "phantom":
      return (
        <g>
          <path d="M36 132 L36 66 Q36 26 80 26 Q124 26 124 66 L124 132 L106 118 L92 132 L80 118 L68 132 L54 118 Z" fill="#6d28d9" stroke="#c4b5fd" strokeWidth="3" />
          <circle cx="64" cy="72" r="9" fill="#f0abfc" />
          <circle cx="96" cy="72" r="9" fill="#f0abfc" />
          <text x="80" y="106" textAnchor="middle" fill="#e9d5ff" fontSize="22" fontWeight="bold">x</text>
        </g>
      );
    case "titan":
      return (
        <g>
          <polygon points="80,14 96,36 64,36" fill="#facc15" />
          <polygon points="40,42 22,26 48,54" fill="#a855f7" />
          <polygon points="120,42 138,26 112,54" fill="#a855f7" />
          <rect x="30" y="36" width="100" height="98" rx="22" fill="#312e81" stroke="#a855f7" strokeWidth="4" />
          <polygon points="48,68 74,78 52,84" fill="#f43f5e" />
          <polygon points="112,68 86,78 108,84" fill="#f43f5e" />
          <rect x="54" y="100" width="52" height="14" rx="4" fill="#0f172a" stroke="#f43f5e" strokeWidth="2" />
        </g>
      );
    default:
      return (
        <g>
          <circle cx="80" cy="80" r="52" fill="#3b82f6" stroke="#93c5fd" strokeWidth="4" />
          <circle cx="62" cy="72" r="8" fill="#fff" />
          <circle cx="98" cy="72" r="8" fill="#fff" />
          <circle cx="64" cy="72" r="4" fill="#0f172a" />
          <circle cx="96" cy="72" r="4" fill="#0f172a" />
          <path d="M62 100 Q80 112 98 100" fill="none" stroke="#fff" strokeWidth="4" strokeLinecap="round" />
        </g>
      );
  }
}
