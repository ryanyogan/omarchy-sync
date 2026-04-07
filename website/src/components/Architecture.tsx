import {
  architectureHeading,
  architectureDescription,
  architectureNodes,
  architectureLinks,
} from "../data/content";

export default function Architecture() {
  return (
    <section className="max-w-7xl mx-auto px-6 py-24">
      <div className="linear-panel rounded-3xl p-12 relative overflow-hidden">
        <div className="absolute top-0 right-0 w-1/2 h-full bg-violet-500/5 blur-[120px] pointer-events-none" />

        <div className="relative z-10 text-center max-w-2xl mx-auto mb-20">
          <h2 className="text-3xl font-semibold mb-4">{architectureHeading}</h2>
          <p className="text-text-secondary">{architectureDescription}</p>
        </div>

        <div className="flex flex-col md:flex-row items-center justify-between gap-8 relative max-w-4xl mx-auto">
          <Node node={architectureNodes[0]} />

          <ConnectorLine link={architectureLinks[0]} />

          <div className="flex flex-col items-center gap-4">
            <div className="w-24 h-24 rounded-full border border-violet-500/20 bg-violet-500/5 flex items-center justify-center shadow-[0_0_40px_rgba(139,92,246,0.1)]">
              <span className="material-symbols-outlined text-accent-violet text-4xl">
                {architectureNodes[1].icon}
              </span>
            </div>
            <span className="text-xs font-mono uppercase tracking-widest text-accent-violet">
              {architectureNodes[1].label}
            </span>
          </div>

          <ConnectorLine link={architectureLinks[1]} />

          <Node node={architectureNodes[2]} />
        </div>
      </div>
    </section>
  );
}

interface NodeProps {
  readonly node: (typeof architectureNodes)[number];
}

function Node({ node }: NodeProps) {
  return (
    <div className="flex flex-col items-center gap-4">
      <div className="w-20 h-20 rounded-2xl bg-white/5 border border-white/10 flex items-center justify-center">
        <span className="material-symbols-outlined text-white/40 text-3xl">
          {node.icon}
        </span>
      </div>
      <span className="text-xs font-mono uppercase tracking-widest text-white/40">
        {node.label}
      </span>
    </div>
  );
}

interface ConnectorLineProps {
  readonly link: (typeof architectureLinks)[number];
}

function ConnectorLine({ link }: ConnectorLineProps) {
  const gradientColor =
    link.color === "violet" ? "via-violet-500/40" : "via-lime-500/40";
  const textColor =
    link.color === "violet" ? "text-accent-violet" : "text-accent-lime";

  return (
    <div
      className={`hidden md:block flex-1 h-px bg-gradient-to-r from-transparent ${gradientColor} to-transparent relative`}
    >
      <div
        className={`absolute -top-3 left-1/2 -translate-x-1/2 px-2 bg-bg-charcoal text-[10px] font-mono ${textColor}`}
      >
        {link.label}
      </div>
    </div>
  );
}
