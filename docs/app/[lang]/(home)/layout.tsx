import { HomeLayout } from 'fumadocs-ui/layouts/home';
import { baseOptions } from '@/lib/layout.shared';

export default async function Layout({
  params,
  children,
}: {
  params: Promise<{ lang: string }>;
  children: React.ReactNode;
}) {
  const { lang } = await params;

  return (
    <div className="dark landing-night flex flex-1 flex-col">
      <HomeLayout {...baseOptions(lang)}>{children}</HomeLayout>
    </div>
  );
}
