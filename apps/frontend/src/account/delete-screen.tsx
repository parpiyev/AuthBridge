import { deleteMe, type MeType } from '@/common/api';
import { describeAccount } from '@/common/contact';
import { ROUTES } from '@/common/router';
import { completeSignOut } from '@/common/session';
import { useSubmit } from '@/common/use-submit';
import { RecentSignIn } from '@/account/recent-sign-in';
import { Heading } from '@/components/heading';
import { Link } from '@/components/link';
import { ErrorAlert } from '@/components/messages';
import { PageLayout } from '@/components/page-layout';
import { RichText } from '@/components/rich-text';
import { useDictionary } from '@/i18n/i18n';

export function DeleteScreen({ me }: { me: MeType }) {
  const dictionary = useDictionary();
  const { submit, isSubmitting, error } = useSubmit();

  function deleteAccount() {
    void submit(async () => {
      await deleteMe(me.id);
      completeSignOut('accountDeleted');
    });
  }

  return (
    <RecentSignIn me={me} route={ROUTES.accountDelete}>
      <PageLayout>
        <Heading title={dictionary.deleteTitle}>{dictionary.deleteText}</Heading>
        <p>
          <RichText
            text={dictionary.deleteWhich}
            values={{ account: <b>{describeAccount(me)}</b> }}
          />
        </p>
        <ErrorAlert error={error} />
        <div className="actions">
          <button
            type="button"
            className="button outline danger"
            disabled={isSubmitting}
            onClick={deleteAccount}
          >
            {dictionary.deleteConfirm}
          </button>
          <Link className="button outline" to={ROUTES.account}>
            {dictionary.cancel}
          </Link>
        </div>
      </PageLayout>
    </RecentSignIn>
  );
}
