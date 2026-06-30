import { render, screen } from '@testing-library/react';
import App from './App';

test('应用启动后显示主界面标题栏路径', async () => {
  render(<App />);
  const pathText = await screen.findByText(/cat \.\/posts\/index\.md/i, {}, { timeout: 3000 });
  expect(pathText).toBeInTheDocument();
});
