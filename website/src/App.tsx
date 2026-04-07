import Navbar from "./components/Navbar";
import Hero from "./components/Hero";
import Integrations from "./components/Integrations";
import Architecture from "./components/Architecture";
import CommandPalette from "./components/CommandPalette";
import CTA from "./components/CTA";
import Footer from "./components/Footer";

export default function App() {
  return (
    <div className="selection:bg-violet-500/30">
      <Navbar />
      <main className="relative overflow-hidden pt-16">
        <div className="absolute top-0 left-0 w-full h-[800px] linear-gradient-bg pointer-events-none" />
        <div className="absolute top-0 left-0 w-full h-[800px] linear-grid opacity-20 pointer-events-none" />
        <Hero />
        <Integrations />
        <Architecture />
        <CommandPalette />
        <CTA />
      </main>
      <Footer />
    </div>
  );
}
