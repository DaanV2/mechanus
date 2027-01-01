/** The icons condition tags can have, by the name that is saved with the condition */
export const CONDITION_ICONS: Record<string, string> = {
  poison: '☠️',
  sleep: '💤',
  fire: '🔥',
  ice: '❄️',
  stun: '💫',
  fear: '😱',
  charm: '💖',
  blind: '🙈',
  deaf: '🙉',
  prone: '⬇️',
  grappled: '✊',
  restrained: '⛓️',
  invisible: '👻',
  shield: '🛡️',
  bless: '✨',
  curse: '🕸️',
  haste: '⚡',
  slow: '🐌',
  bleed: '🩸',
  other: '❗'
};

export const conditionIcon = (name: string) => CONDITION_ICONS[name] ?? CONDITION_ICONS.other;
