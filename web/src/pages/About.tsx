import { motion } from 'framer-motion';
import { BookOpen, Coffee, Headphones, MapPin } from 'lucide-react';
import { SITE } from '../config/constants';
import Breadcrumb from '../components/ui/Breadcrumb';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

const stagger = {
  animate: { transition: { staggerChildren: 0.08 } },
};

const TIMELINE = [
  { year: '2025', desc: '独立开发', highlight: 'Borealis', suffix: '博客引擎 · 全栈重构' },
  { year: '2024', desc: '开源贡献突破', highlight: '500+ PR', suffix: ' · 开始学习 Rust' },
  { year: '2022', desc: '成为', highlight: 'Senior Engineer', suffix: ' · 主导微服务架构迁移' },
  { year: '2020', desc: '加入', highlight: 'Startup', suffix: ' · 从零搭建技术团队和基础设施' },
  { year: '2017', desc: '写下第一行', highlight: 'Hello World', suffix: ' · 开始编程之旅' },
];

const TECH = [
  { name: 'TypeScript', pct: 95 },
  { name: 'React / Next', pct: 92 },
  { name: 'Node.js', pct: 90 },
  { name: 'Go', pct: 85 },
  { name: 'Rust', pct: 60 },
  { name: 'K8s / Docker', pct: 80 },
];

const STATS = [
  { n: '128', l: 'Posts' },
  { n: '32', l: 'Projects' },
  { n: '2.4k', l: 'Stars' },
  { n: '8', l: 'Years Exp' },
];

export default function About() {
  return (
    <motion.div variants={stagger} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'about' },
        ]} />
      </motion.div>

      {/* Hero */}
      <motion.div variants={fadeUp} className="mb-8">
        <h1 className="font-mono text-[28px] sm:text-[32px] md:text-[42px] font-bold leading-tight mb-2 break-words bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
          About Me
        </h1>
        <div className="text-sm text-text-dim font-mono">
          cat ./about.md // 关于我
        </div>
      </motion.div>

      <div className="flex flex-col gap-7">
        {/* Bio */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Bio</BlockTitle>
          <div className="text-sm md:text-[15px] leading-relaxed text-text font-sans">
            大家好，我是 <span className="text-cyan">Nexus Chen</span>，一名 <span className="text-purple">全栈工程师</span>，开源爱好者，也是这个博客的创建者。
            <br /><br />
            从 <span className="text-green">2017</span> 年开始写第一行代码到现在，我一直在探索如何用技术创造有价值的东西。
            我热衷于 <span className="text-cyan">Rust</span>、<span className="text-cyan">Go</span>、<span className="text-cyan">TypeScript</span> 和 <span className="text-cyan">分布式系统</span>——
            也喜欢折腾前端、DevOps、以及一切让开发体验更好的工具。
            <br /><br />
            工作之余，我在 GitHub 上维护着一些小众但实用的开源项目，
            偶尔在技术社区写写文章，或者研究新的编程语言。
            <br /><br />
            <span className="text-text-dim text-sm">"Build things that matter. Write code that lasts."</span>
          </div>
        </motion.div>

        {/* Stats */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Statistics</BlockTitle>
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
            {STATS.map(s => (
              <div key={s.l} className="bg-surface-3 border border-border rounded p-3.5 text-center">
                <div className="text-xl md:text-2xl font-bold text-cyan font-mono">{s.n}</div>
                <div className="text-[10px] text-text-dim uppercase tracking-wider mt-1">{s.l}</div>
              </div>
            ))}
          </div>
        </motion.div>

        {/* Timeline */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Timeline</BlockTitle>
          <div className="flex flex-col gap-4">
            {TIMELINE.map((item, idx) => (
              <div key={item.year} className="flex gap-4 relative pl-5">
                <div className="absolute left-0 top-1.5 w-2 h-2 rounded-full bg-cyan" />
                {idx !== TIMELINE.length - 1 && (
                  <div className="absolute left-[3.5px] top-4 bottom-[-16px] w-px bg-border" />
                )}
                <div className="min-w-[50px] text-sm font-bold text-purple font-mono">{item.year}</div>
                <div className="text-sm text-text font-sans">
                  {item.desc} <span className="text-text-dim">{item.highlight}</span> {item.suffix}
                </div>
              </div>
            ))}
          </div>
        </motion.div>

        {/* Tech Stack */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Tech Stack</BlockTitle>
          <div className="flex flex-col gap-2.5">
            {TECH.map(t => (
              <div key={t.name} className="flex items-center gap-3">
                <span className="w-[100px] shrink-0 text-xs text-text">{t.name}</span>
                <div className="flex-1 h-1.5 bg-surface-3 rounded-full overflow-hidden">
                  <div
                    className="h-full rounded-full bg-gradient-to-r from-cyan to-purple transition-all duration-1000"
                    style={{ width: `${t.pct}%` }}
                  />
                </div>
                <span className="w-8 text-[11px] text-text-dim text-right font-mono">{t.pct}</span>
              </div>
            ))}
          </div>
        </motion.div>

        {/* Connect */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Connect</BlockTitle>
          <div className="flex gap-2.5 flex-wrap">
            {[
              { label: 'GitHub', url: 'https://github.com' },
              { label: 'Twitter', url: 'https://twitter.com' },
              { label: 'RSS', url: '/rss.xml' },
              { label: 'Email', url: `mailto:${SITE.author.email}` },
              { label: 'LinkedIn', url: 'https://linkedin.com' },
            ].map(link => (
              <a
                key={link.label}
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
                className="flex items-center gap-1.5 px-4 py-2 bg-surface-3 border border-border rounded text-xs text-text-dim hover:text-cyan hover:border-cyan hover:-translate-y-0.5 transition-all no-underline"
              >
                {link.label}
              </a>
            ))}
          </div>
        </motion.div>

        {/* Currently */}
        <motion.div variants={fadeUp} className="bg-surface-2 border border-border rounded-lg p-5 md:p-6">
          <BlockTitle>Currently</BlockTitle>
          <div className="text-xs md:text-sm text-text-dim leading-relaxed font-sans space-y-1.5">
            <div className="flex items-center gap-1.5"><BookOpen className="w-3.5 h-3.5" /> 在读：<span className="text-yellow">{SITE.author.reading}</span> —— 经典常读常新</div>
            <div className="flex items-center gap-1.5"><Headphones className="w-3.5 h-3.5" /> 在听：<span className="text-green">{SITE.author.listening}</span> —— 写代码必备</div>
            <div className="flex items-center gap-1.5"><Coffee className="w-3.5 h-3.5" /> 状态：<span className="text-cyan">{SITE.author.status}</span></div>
            <div className="flex items-center gap-1.5"><MapPin className="w-3.5 h-3.5" /> 位置：<span className="text-purple">{SITE.author.location}</span></div>
          </div>
        </motion.div>

      </div>
    </motion.div>
  );
}

function BlockTitle({ children }: { children: string }) {
  return (
    <div className="flex items-center gap-2 text-[11px] text-text-dim uppercase tracking-wider mb-3.5">
      <span className="text-purple">{'//'}</span>
      {children}
    </div>
  );
}
