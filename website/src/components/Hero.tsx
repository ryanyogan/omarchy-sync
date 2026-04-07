import {
  heroBadge,
  heroHeadline,
  heroSubtitle,
  installCommand,
  codePreview,
} from "../data/content";

function CodePreview() {
  return (
    <div className="hidden lg:block mt-0">
      <div className="linear-panel rounded-xl p-1 relative">
        <div className="bg-code-bg rounded-lg p-6 font-mono text-xs leading-relaxed border border-white/5">
          <div className="flex items-center gap-2 mb-6">
            <div className="w-2.5 h-2.5 rounded-full bg-white/10" />
            <div className="w-2.5 h-2.5 rounded-full bg-white/10" />
            <div className="w-2.5 h-2.5 rounded-full bg-white/10" />
            <span className="ml-4 text-white/40">{codePreview.filename}</span>
          </div>

          <div className="space-y-1">
            {codePreview.lines.map((line, i) => {
              if ("key" in line && line.key) {
                return (
                  <p key={i}>
                    <span
                      className={
                        line.keyColor === "violet"
                          ? "text-accent-violet"
                          : "text-accent-lime"
                      }
                    >
                      {line.key}
                    </span>
                    {line.value ? `: ${line.value}` : ":"}
                  </p>
                );
              }
              if ("label" in line && line.label) {
                return (
                  <p
                    key={i}
                    className={`${line.indent === 1 ? "pl-4" : "pl-8"} ${line.marginTop ? "mt-2" : ""}`}
                  >
                    <span
                      className={
                        line.color === "lime"
                          ? "text-accent-lime"
                          : "text-accent-violet"
                      }
                    >
                      {line.label}
                    </span>
                  </p>
                );
              }
              if ("text" in line && line.text) {
                return (
                  <p
                    key={i}
                    className={`${line.indent === 2 ? "pl-8" : "pl-4"} text-white/60`}
                  >
                    {line.text}
                  </p>
                );
              }
              return null;
            })}

            <p className="mt-4 text-white/40">{codePreview.comment}</p>
            <div className="flex items-center gap-2 mt-2">
              <span className="text-accent-lime">{codePreview.status.icon}</span>
              <span className="text-lime-500/80">{codePreview.status.text}</span>
            </div>
          </div>
        </div>

        <div className="absolute -bottom-6 -right-6 w-32 h-32 bg-violet-500/10 blur-3xl" />
        <div className="absolute -top-6 -left-6 w-32 h-32 bg-lime-500/10 blur-3xl" />
      </div>
    </div>
  );
}

export default function Hero() {
  return (
    <section className="max-w-7xl mx-auto px-6 pt-32 pb-24 grid lg:grid-cols-[1.2fr_0.8fr] gap-12 items-start relative z-10">
      <div className="space-y-10 max-w-2xl">
        <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full border border-violet-500/20 bg-violet-500/5 text-xs font-medium text-accent-violet">
          <span className="w-1.5 h-1.5 rounded-full bg-accent-violet" />
          {heroBadge}
        </div>

        <div className="space-y-6">
          <h1 className="text-5xl md:text-7xl font-semibold tracking-tight leading-[1.1] shimmer-text">
            {heroHeadline.split("\n").map((line, i) => (
              <span key={i}>
                {line}
                {i === 0 && <br />}
              </span>
            ))}
          </h1>
          <p className="text-text-secondary text-xl leading-relaxed">
            {heroSubtitle}
          </p>
        </div>

        <div className="flex flex-col sm:flex-row items-center gap-4">
          <div className="w-full sm:w-auto flex items-center gap-3 px-4 py-2.5 rounded-lg border border-white/10 bg-white/5 font-mono text-sm text-text-secondary">
            <span className="text-accent-violet">$</span>
            <code>{installCommand}</code>
            <span className="material-symbols-outlined text-xs ml-auto cursor-pointer hover:text-white">
              content_copy
            </span>
          </div>
          <button className="w-full sm:w-auto bg-white text-black text-sm font-semibold px-6 py-3 rounded-lg hover:bg-gray-200 transition-colors">
            Read the docs
          </button>
        </div>
      </div>

      <CodePreview />
    </section>
  );
}
