import { ROUTES } from '@/common/router';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { PageLayout } from '@/components/page-layout';
import { useDictionary } from '@/i18n/i18n';

export function NotFoundScreen() {
  const dictionary = useDictionary();

  return (
    <PageLayout>
      <Heading title={dictionary.notFoundTitle}>{dictionary.notFoundText}</Heading>
      <div>
        <Link className="button" to={ROUTES.home}>
          {dictionary.toHome}
        </Link>
      </div>
    </PageLayout>
  );
}
