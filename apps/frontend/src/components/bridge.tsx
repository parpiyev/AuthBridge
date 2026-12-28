import type { ReactNode } from 'react';
import { FacebookLogo, GoogleLogo, MailIcon, TelegramLogo } from '@/components/icons';

const PYLON = { x: 520, y: 190 };
const DECK_Y = 640;
const THIN_CABLE_STEP = 48;
const BADGE_RADIUS = 34;

const THIN_CABLES = Array.from({ length: 21 }, (_, index) => 40 + index * THIN_CABLE_STEP)
  .filter((x) => Math.abs(x - PYLON.x) >= 40)
  .map((x) => {
    const startY = PYLON.y + (480 - Math.abs(x - PYLON.x)) * 0.28;

    return `M${PYLON.x} ${startY}L${x} ${DECK_Y}`;
  });

// A thick cable that ends in the badge of one sign-in method.
function MethodCable({ x, children }: { x: number; children: ReactNode }) {
  return (
    <>
      <path
        d={`M${PYLON.x} ${PYLON.y}L${x} ${DECK_Y}`}
        stroke="var(--cable-strong)"
        strokeWidth="3"
      />
      <circle cx={x} cy={DECK_Y} r={BADGE_RADIUS} fill="var(--cable-strong)" />
      <g className="badge-icon" transform={`translate(${x - 15} ${DECK_Y - 15}) scale(1.5)`}>
        {children}
      </g>
    </>
  );
}

// A cable-stayed bridge: four cables carry the four sign-in methods to one pylon.
export function Bridge() {
  return (
    <svg
      className="bridge"
      viewBox="0 0 1040 900"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden="true"
    >
      <rect x="-2000" y={DECK_Y + 14} width="5000" height="3000" fill="var(--water-deep)" />
      <path d={THIN_CABLES.join('')} stroke="var(--cable)" strokeWidth="1.5" opacity=".6" />
      <path d={`M-2000 ${DECK_Y + 7}H3000`} stroke="var(--deck)" strokeWidth="14" />
      <path d={`M${PYLON.x} 150V820`} stroke="var(--pylon)" strokeWidth="22" />
      <MethodCable x={270}>
        <GoogleLogo />
      </MethodCable>
      <MethodCable x={400}>
        <FacebookLogo />
      </MethodCable>
      <MethodCable x={640}>
        <TelegramLogo />
      </MethodCable>
      <MethodCable x={770}>
        <MailIcon />
      </MethodCable>
    </svg>
  );
}
