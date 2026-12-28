import { marked } from 'marked';
import type { MouseEvent } from 'react';
import { isPlainClick, navigate, ROUTES, toRoute } from '@/common/router';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { PageLayout } from '@/components/page-layout';
import { type LanguageType, useDictionary, useLanguage } from '@/i18n/i18n';
import dataDeletionEn from '../../../../docs/legal/data-deletion.en.md?raw';
import dataDeletionRu from '../../../../docs/legal/data-deletion.ru.md?raw';
import dataDeletionUz from '../../../../docs/legal/data-deletion.uz.md?raw';
import privacyEn from '../../../../docs/legal/privacy.en.md?raw';
import privacyRu from '../../../../docs/legal/privacy.ru.md?raw';
import privacyUz from '../../../../docs/legal/privacy.uz.md?raw';
import termsEn from '../../../../docs/legal/terms.en.md?raw';
import termsRu from '../../../../docs/legal/terms.ru.md?raw';
import termsUz from '../../../../docs/legal/terms.uz.md?raw';

export type LegalDocumentType = 'privacy' | 'dataDeletion' | 'terms';

const LEGAL_TEXTS: Record<LegalDocumentType, Record<LanguageType, string>> = {
  privacy: { uz: privacyUz, ru: privacyRu, en: privacyEn },
  dataDeletion: { uz: dataDeletionUz, ru: dataDeletionRu, en: dataDeletionEn },
  terms: { uz: termsUz, ru: termsRu, en: termsEn },
};

// Links between the documents stay inside the app.
function followInnerLink(event: MouseEvent<HTMLElement>) {
  const anchor = event.target instanceof Element && event.target.closest('a');
  const route = anchor ? toRoute(anchor.getAttribute('href')) : null;
  if (!route || !isPlainClick(event)) return;

  event.preventDefault();
  navigate(route);
}

export function LegalScreen({ document }: { document: LegalDocumentType }) {
  const language = useLanguage();
  const [titleLine, ...bodyLines] = LEGAL_TEXTS[document][language].split('\n');

  return (
    <PageLayout>
      <Heading title={titleLine.replace(/^# /, '')} />
      {/* Our own text from docs/legal, so it is safe to insert as HTML. */}
      <article
        className="legal"
        onClick={followInnerLink}
        dangerouslySetInnerHTML={{ __html: marked.parse(bodyLines.join('\n'), { async: false }) }}
      />
      <p className="links">
        <Link to={ROUTES.home}>{useDictionary().toHome}</Link>
      </p>
    </PageLayout>
  );
}
