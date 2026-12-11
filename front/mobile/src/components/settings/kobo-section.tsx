import React, { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, Alert, Share, View } from 'react-native';
import { useTranslation } from 'react-i18next';
import { errorKey } from '../../api/api-error';
import { KoboLinkResponse } from '../../api/types/uploads';
import { uploadsApi } from '../../api/uploads-api';
import { colors, radii, spacing } from '../../theme';
import { SButton } from '../ui/s-button';
import { SText } from '../ui/s-text';
import { SectionTitle } from '../ui/setting-row';

/** The link of the read only page the Kobo browser opens to download the results of the last 24 h. */
export function KoboSection() {
  const { t } = useTranslation();
  const [link, setLink] = useState<KoboLinkResponse | null>(null);
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(() => {
    setFailed(false);
    uploadsApi
      .koboLink()
      .then(setLink)
      .catch(() => setFailed(true));
  }, []);

  useEffect(load, [load]);

  const rotate = async () => {
    setBusy(true);
    try {
      setLink(await uploadsApi.rotateKoboLink());
    } catch (err) {
      Alert.alert(t('errors.title'), t(errorKey(err)));
    } finally {
      setBusy(false);
    }
  };

  const confirmRotate = () =>
    Alert.alert(t('settings.kobo.rotateTitle'), t('settings.kobo.rotateBody'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('settings.kobo.rotate'), onPress: () => void rotate() },
    ]);

  return (
    <>
      <SectionTitle>{t('settings.kobo.title')}</SectionTitle>
      <SText variant="small" tone="textSecondary" style={{ marginBottom: spacing.sm }}>
        {t('settings.kobo.hint')}
      </SText>
      {link ? (
        <View style={{ gap: spacing.sm }}>
          <SText
            selectable
            variant="body"
            style={{
              backgroundColor: colors.surface,
              borderRadius: radii.md,
              paddingHorizontal: spacing.md,
              paddingVertical: spacing.sm,
            }}
          >
            {link.url}
          </SText>
          <View style={{ flexDirection: 'row', gap: spacing.sm }}>
            <SButton
              compact
              icon="share"
              label={t('settings.kobo.share')}
              onPress={() => void Share.share({ message: link.url })}
            />
            <SButton
              variant="secondary"
              compact
              label={t('settings.kobo.rotate')}
              loading={busy}
              onPress={confirmRotate}
            />
          </View>
        </View>
      ) : failed ? (
        <SButton variant="secondary" compact label={t('common.retry')} onPress={load} />
      ) : (
        <ActivityIndicator color={colors.primary} />
      )}
    </>
  );
}
