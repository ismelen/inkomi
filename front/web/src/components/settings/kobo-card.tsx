import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadsApi } from '../../api/uploads-api';
import { KoboLinkResponse } from '../../api/types/uploads';
import { showError, useToast } from '../../stores/use-toast';
import { Button } from '../ui/button';
import { Card } from '../ui/card';
import { Modal } from '../ui/modal';
import { Spinner } from '../ui/spinner';

/** The link of the read only page the Kobo browser opens to download the results of the last 24 h. */
export function KoboCard() {
  const { t } = useTranslation();
  const [link, setLink] = useState<KoboLinkResponse | null>(null);
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [confirmRotate, setConfirmRotate] = useState(false);

  const load = () => {
    setFailed(false);
    uploadsApi
      .koboLink()
      .then(setLink)
      .catch((err) => {
        setFailed(true);
        showError(err);
      });
  };

  useEffect(load, []);

  const copy = async () => {
    if (!link) return;
    try {
      await navigator.clipboard.writeText(link.url);
      useToast.getState().show(t('settings.kobo.copied'));
    } catch (err) {
      showError(err);
    }
  };

  const rotate = async () => {
    setConfirmRotate(false);
    setBusy(true);
    try {
      setLink(await uploadsApi.rotateKoboLink());
      useToast.getState().show(t('settings.kobo.rotated'));
    } catch (err) {
      showError(err);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card title={t('settings.kobo.title')}>
      <p className="mb-3 text-sm text-muted">{t('settings.kobo.hint')}</p>
      {link ? (
        <div className="flex flex-col gap-3">
          <p className="rounded-input bg-subtle px-3 py-2.5 font-mono text-sm break-all select-all">
            {link.url}
          </p>
          <div className="flex flex-wrap gap-3">
            <Button size="sm" onClick={() => void copy()}>
              {t('settings.kobo.copy')}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              loading={busy}
              onClick={() => setConfirmRotate(true)}
            >
              {t('settings.kobo.rotate')}
            </Button>
          </div>
        </div>
      ) : failed ? (
        <Button variant="secondary" size="sm" onClick={load}>
          {t('common.retry')}
        </Button>
      ) : (
        <Spinner />
      )}

      <Modal
        open={confirmRotate}
        onClose={() => setConfirmRotate(false)}
        title={t('settings.kobo.rotateTitle')}
        size="sm"
        footer={
          <>
            <Button variant="secondary" onClick={() => setConfirmRotate(false)}>
              {t('common.cancel')}
            </Button>
            <Button onClick={() => void rotate()}>{t('settings.kobo.rotate')}</Button>
          </>
        }
      >
        <p className="text-base">{t('settings.kobo.rotateBody')}</p>
      </Modal>
    </Card>
  );
}
