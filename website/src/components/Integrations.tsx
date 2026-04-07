import { integrations } from "../data/content";

const hoverBorderMap = {
  violet: "hover:border-violet-500/30",
  lime: "hover:border-lime-500/30",
  white: "hover:border-white/20",
} as const;

const iconBgMap = {
  violet: "bg-violet-500/10 text-accent-violet",
  lime: "bg-lime-500/10 text-accent-lime",
  white: "bg-white/5 text-white/60",
} as const;

export default function Integrations() {
  return (
    <section className="max-w-7xl mx-auto px-6 py-32">
      <div className="mb-16">
        <h2 className="text-3xl font-semibold mb-4">Supported Integrations</h2>
        <p className="text-text-secondary">
          Deep, native support for the core components of your workflow.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-12 gap-3">
        {integrations.map((card) => (
          <div
            key={card.title}
            className={`${card.span === 8 ? "md:col-span-8" : "md:col-span-4"} linear-panel rounded-2xl p-8 group ${hoverBorderMap[card.hoverColor]} transition-all ${card.tools ? "flex flex-col md:flex-row gap-8 items-center" : ""}`}
          >
            <div className={card.tools ? "flex-1" : "flex flex-col h-full"}>
              <div
                className={`w-10 h-10 rounded-lg ${iconBgMap[card.iconBgColor]} flex items-center justify-center mb-6`}
              >
                <span className="material-symbols-outlined">{card.icon}</span>
              </div>
              <h3 className="text-xl font-medium mb-3">{card.title}</h3>
              <p className={`text-text-secondary ${card.tags ? "mb-8" : ""}`}>
                {card.description}
              </p>
              {card.tags && (
                <div className="mt-auto flex gap-4 text-xs font-mono text-white/40">
                  {card.tags.map((tag) => (
                    <span key={tag}>{tag}</span>
                  ))}
                </div>
              )}
            </div>

            {card.tools && (
              <div className="shrink-0 grid grid-cols-2 gap-2">
                {card.tools.map((tool) => (
                  <div
                    key={tool}
                    className="w-16 h-16 rounded-xl bg-white/5 border border-white/5 flex items-center justify-center text-white/20 font-mono text-xs"
                  >
                    {tool}
                  </div>
                ))}
              </div>
            )}
          </div>
        ))}
      </div>
    </section>
  );
}
