import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { FileText, Flame, Package, Rocket, Tag as TagIcon, Coffee } from 'lucide-react';
import { fetchPosts, fetchFeaturedPost } from '../services/api';
import PostCard from '../components/ui/PostCard';
import PostCardSkeleton from '../components/skeleton/PostCardSkeleton';
import Tag from '../components/ui/Tag';

const stagger = {
  animate: { transition: { staggerChildren: 0.08 } },
};

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

export default function Home() {
  const { data: posts, isLoading } = useQuery({ queryKey: ['posts'], queryFn: fetchPosts });
  const { data: featured } = useQuery({ queryKey: ['featured'], queryFn: fetchFeaturedPost });

  return (
    <motion.div variants={stagger} initial="initial" animate="animate">
      {/* ASCII decoration */}
      <pre className="absolute right-12 top-8 text-[10px] text-cyan/15 leading-tight pointer-events-none font-mono hidden md:block">
{`    ╔═══════════════════════════╗
    ║   > HELLO_WORLD.exe       ║
    ║   > LOADING THOUGHTS...   ║
    ║   > STATUS: CREATING      ║
    ╚═══════════════════════════╝`}
      </pre>

      {/* Breadcrumb */}
      <motion.div variants={fadeUp} className="text-xs text-text-dim mb-4 font-mono">
        ~/blog <span className="text-cyan">›</span> posts <span className="text-cyan">›</span> <span className="text-cyan">index</span>
      </motion.div>

      {/* Hero */}
      <motion.div variants={fadeUp} className="mb-10">
        <h1 className="font-mono text-[28px] sm:text-[32px] md:text-[42px] font-bold leading-tight mb-3 break-words bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
          console.log("Hi, I'm Nexus.")
        </h1>
        <div className="text-xs sm:text-sm text-text-dim font-mono break-all sm:break-words">
          <span className="text-purple">const</span> me = {'{'}
          <br />
          &nbsp;&nbsp;role: <span className="text-green">"Full-Stack Engineer"</span>,
          <br />
          &nbsp;&nbsp;focus: [<span className="text-green">"distributed systems"</span>, <span className="text-green">"DX"</span>, <span className="text-green">"AI infra"</span>],
          <br />
          &nbsp;&nbsp;coffee: <span className="text-cyan">Infinity</span>, <span className="text-text-dim italic">{'// '}<Coffee className="w-3 h-3 inline" /></span>
          <br />
          {'};'}
          <span className="inline-block w-2.5 h-[18px] bg-cyan align-middle ml-0.5 animate-blink" />
        </div>
      </motion.div>

      {/* Tabs */}
      <motion.div variants={fadeUp} className="flex gap-0.5 border-b border-border mb-6 flex-wrap">
        {[
          { icon: <FileText className="w-3.5 h-3.5" />, label: 'latest.md', key: 'latest' },
          { icon: <Flame className="w-3.5 h-3.5" />, label: 'popular.md', key: 'popular' },
          { icon: <TagIcon className="w-3.5 h-3.5" />, label: 'tagged.md', key: 'tagged' },
          { icon: <Package className="w-3.5 h-3.5" />, label: 'series/', key: 'series' },
        ].map(tab => (
          <button
            key={tab.key}
            className={`flex items-center gap-1.5 px-4 py-2 text-xs whitespace-nowrap border-b-2 border-transparent transition-all hover:text-text hover:bg-white/5 ${
              tab.key === 'latest' ? 'text-cyan border-cyan bg-cyan/5' : 'text-text-dim'
            }`}
          >
            {tab.icon} {tab.label} <span className="opacity-30 text-[10px]">×</span>
          </button>
        ))}
      </motion.div>

      {/* Featured */}
      {featured && (
        <motion.div
          variants={fadeUp}
          className="relative bg-gradient-to-br from-purple/8 to-cyan/8 border border-purple/20 rounded-lg p-5 mb-6 overflow-hidden"
        >
          <span className="absolute top-2 right-3 text-[9px] text-purple tracking-wider font-bold">
            FEATURED
          </span>
          <h3 className="font-sans text-xl font-bold text-text mb-2 break-words flex items-center gap-2">
            <Rocket className="w-5 h-5 text-purple" /> {featured.title}
          </h3>
          <p className="text-[13px] text-text-dim leading-relaxed mb-3 break-words">{featured.excerpt}</p>
          <div className="flex gap-1.5 flex-wrap">
            {featured.tags.map(t => (
              <Tag key={t.label} label={t.label} className={t.className} />
            ))}
          </div>
        </motion.div>
      )}

      {/* Post list */}
      <motion.div variants={fadeUp} className="flex flex-col gap-4">
        {isLoading
          ? Array.from({ length: 4 }).map((_, i) => <PostCardSkeleton key={i} />)
          : (posts ?? []).map(post => (
              <motion.div key={post.id} variants={fadeUp}>
                <PostCard post={post} />
              </motion.div>
            ))}
      </motion.div>
    </motion.div>
  );
}
