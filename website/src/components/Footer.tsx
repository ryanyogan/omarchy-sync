import {
  siteTitle,
  footerTagline,
  footerLinks,
  footerCopyright,
} from "../data/content";

export default function Footer() {
  return (
    <footer className="border-t border-white/5 py-12">
      <div className="max-w-7xl mx-auto px-6 flex flex-col md:flex-row justify-between items-start md:items-center gap-8">
        <div>
          <div className="text-sm font-semibold tracking-wider uppercase mb-2">
            {siteTitle}
          </div>
          <p className="text-xs text-text-secondary">{footerTagline}</p>
        </div>
        <div className="flex gap-8 text-xs text-text-secondary font-medium">
          {footerLinks.map((link) => (
            <a
              key={link.label}
              href={link.href}
              className="hover:text-white transition-colors"
            >
              {link.label}
            </a>
          ))}
        </div>
        <div className="text-xs text-white/20 font-mono">{footerCopyright}</div>
      </div>
    </footer>
  );
}
