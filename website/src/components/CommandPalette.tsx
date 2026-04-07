import {
  commandPaletteHeading,
  commandPaletteSubtitle,
  cliExamples,
} from "../data/content";

export default function CommandPalette() {
  return (
    <section className="max-w-7xl mx-auto px-6 py-24">
      <div className="flex items-end justify-between mb-12">
        <div className="space-y-2">
          <h2 className="text-3xl font-semibold">{commandPaletteHeading}</h2>
          <p className="text-text-secondary">{commandPaletteSubtitle}</p>
        </div>
        <a
          href="#"
          className="text-sm text-accent-violet hover:brightness-125 flex items-center gap-1"
        >
          View CLI Reference{" "}
          <span className="material-symbols-outlined text-sm">
            arrow_forward
          </span>
        </a>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {cliExamples.map((example) => (
          <div
            key={example.title}
            className="bg-code-bg border border-white/5 rounded-xl p-6 font-mono text-sm group"
          >
            <div className="flex justify-between items-center mb-4 text-white/40 text-xs">
              <span>{example.title}</span>
              <span className="group-hover:text-white transition-colors cursor-pointer">
                ?
              </span>
            </div>
            <div className="space-y-1">
              <p className="text-accent-violet">{example.command}</p>
              {example.output.map((line, i) => (
                <p key={i} className="text-white/60">
                  {line.text}
                  {line.highlight && (
                    <span
                      className={
                        line.highlightColor === "lime"
                          ? "text-accent-lime"
                          : "text-accent-violet"
                      }
                    >
                      {line.highlight}
                    </span>
                  )}
                </p>
              ))}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
