import React from 'react';
import { View } from 'react-native';
import { useTranslation } from 'react-i18next';
import { colors, radii, spacing } from '../../theme';
import {
  downloadablesOf,
  isCancelled,
  isFolder,
  treeError,
  treeSize,
  UploadTree,
} from '../../models/upload-tree';
import { formatBytes } from '../../utils/format';
import { IconName } from '../icons/icons';
import { SIcon } from '../ui/s-icon';
import { SIconButton } from '../ui/s-icon-button';
import { SText } from '../ui/s-text';

type Outcome = 'sent' | 'failed' | 'cancelled';

const outcomeStyle: Record<
  Outcome,
  { icon: IconName; tone: 'success' | 'danger' | 'textSecondary'; key: string }
> = {
  sent: { icon: 'check_circle', tone: 'success', key: 'activity.doneSent' },
  failed: { icon: 'error', tone: 'danger', key: 'activity.doneFailed' },
  cancelled: { icon: 'close', tone: 'textSecondary', key: 'activity.doneCancelled' },
};

/** An upload that finished while the app was open, kept in the queue until dismissed. */
export function DoneCard({ tree, onDismiss }: { tree: UploadTree; onDismiss: () => void }) {
  const { t } = useTranslation();
  const outcome: Outcome = isCancelled(tree)
    ? 'cancelled'
    : treeError(tree) !== null
      ? 'failed'
      : 'sent';
  const style = outcomeStyle[outcome];
  const toneColor = colors[style.tone];
  const files = downloadablesOf(tree).length;
  const summary = [
    isFolder(tree) ? t('history.books', { count: Math.max(files, 1) }) : '',
    outcome === 'sent' ? formatBytes(treeSize(tree)) : '',
  ]
    .filter(Boolean)
    .join(' · ');

  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: spacing.md,
        borderWidth: 1,
        borderColor: outcome === 'sent' ? colors.success : colors.border,
        borderRadius: radii.lg,
        paddingVertical: spacing.md,
        paddingLeft: spacing.lg,
        paddingRight: spacing.sm,
      }}
    >
      <SIcon name={style.icon} size={24} color={toneColor} />
      <View style={{ flex: 1, gap: spacing.xxs }}>
        <SText variant="label" numberOfLines={2}>
          {tree.root.title}
        </SText>
        <SText variant="small" tone={style.tone}>
          {t(style.key)}
        </SText>
        {!!summary && (
          <SText variant="small" tone="textSecondary">
            {summary}
          </SText>
        )}
      </View>
      <SIconButton icon="close" label={t('activity.dismiss')} size={20} onPress={onDismiss} />
    </View>
  );
}
