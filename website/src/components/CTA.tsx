import { ctaHeading, ctaSubtitle } from "../data/content";

export default function CTA() {
  return (
    <section className="max-w-7xl mx-auto px-6 py-32">
      <div className="linear-panel rounded-[2.5rem] p-16 text-center relative overflow-hidden">
        <div className="absolute top-0 left-0 w-full h-full linear-grid opacity-10 pointer-events-none" />

        <div className="relative z-10 max-w-xl mx-auto space-y-8">
          <h2 className="text-4xl font-semibold tracking-tight">
            {ctaHeading}
          </h2>
          <p className="text-text-secondary text-lg">{ctaSubtitle}</p>
          <div className="flex flex-col sm:flex-row justify-center gap-4 pt-4">
            <button className="bg-accent-violet hover:brightness-110 text-white font-medium px-8 py-3 rounded-lg transition-all shadow-xl shadow-violet-500/20">
              Start for free
            </button>
            <button className="bg-white/5 hover:bg-white/10 text-white border border-white/10 font-medium px-8 py-3 rounded-lg transition-all">
              Schedule a demo
            </button>
          </div>
        </div>
      </div>
    </section>
  );
}
