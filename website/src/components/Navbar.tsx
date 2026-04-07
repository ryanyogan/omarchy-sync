import { siteTitle, navLinks } from "../data/content";

export default function Navbar() {
  return (
    <nav className="fixed top-0 w-full z-50 border-b border-white/5 bg-bg-deep/80 backdrop-blur-md">
      <div className="max-w-7xl mx-auto px-6 h-16 flex items-center justify-between">
        <div className="flex items-center gap-8">
          <div className="text-sm font-semibold tracking-wider uppercase">
            Omarchy{" "}
            <span className="text-accent-violet">
              {siteTitle.split(" ")[1]}
            </span>
          </div>
          <div className="hidden md:flex items-center gap-6">
            {navLinks.map((link) => (
              <a
                key={link.label}
                href={link.href}
                className="text-sm text-text-secondary hover:text-white transition-colors"
              >
                {link.label}
              </a>
            ))}
          </div>
        </div>
        <div className="flex items-center gap-4">
          <a
            href="#"
            className="text-sm text-text-secondary hover:text-white px-3 py-1.5 transition-colors"
          >
            Log in
          </a>
          <button className="bg-accent-violet hover:brightness-110 text-white text-sm font-medium px-4 py-1.5 rounded-md transition-all shadow-lg shadow-violet-500/20">
            Get Started
          </button>
        </div>
      </div>
    </nav>
  );
}
