import { useState, useEffect } from 'react';
import { motion, AnimatePresence } from 'framer-motion';

const bootLines = [
  '[ OK ] Starting nexus.blog kernel...',
  '[ OK ] Loading modules: react, node, go, rust',
  '[ OK ] Mounting /dev/creativity',
  '[ OK ] Initializing neural network...',
  '[ OK ] Brewing coffee ☕☕☕',
  '[ OK ] Welcome, developer.',
];

export default function BootScreen() {
  const [visible, setVisible] = useState(true);
  const [text, setText] = useState('');

  useEffect(() => {
    let i = 0;
    const id = setInterval(() => {
      if (i < bootLines.length) {
        setText(prev => prev + bootLines[i] + '\n');
        i++;
      } else {
        clearInterval(id);
        setTimeout(() => setVisible(false), 500);
      }
    }, 220);

    return () => clearInterval(id);
  }, []);

  return (
    <AnimatePresence>
      {visible && (
        <motion.div
          className="fixed inset-0 z-[9999] bg-surface flex items-center justify-center flex-col"
          exit={{ opacity: 0 }}
          transition={{ duration: 0.6 }}
        >
          <pre
            className="text-green text-[11px] leading-relaxed font-mono"
            style={{ textShadow: '0 0 10px rgb(var(--green) / 0.5)' }}
          >
            {text}
          </pre>
          <div
            className="mt-5 w-[300px] h-1 border border-border overflow-hidden rounded"
            style={{ backgroundColor: 'var(--boot-bar)' }}
          >
            <motion.div
              className="h-full bg-gradient-to-r from-cyan to-purple rounded"
              initial={{ width: '0%' }}
              animate={{ width: '100%' }}
              transition={{ duration: 1.8, ease: 'easeOut' }}
            />
          </div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
