import React from 'react';
import { FlatList, View } from 'react-native';
import { useTranslation } from 'react-i18next';
import { ActivityCard } from '../../src/components/activity/activity-card';
import { DoneCard } from '../../src/components/activity/done-card';
import { Header } from '../../src/components/ui/header';
import { SButton } from '../../src/components/ui/s-button';
import { Screen } from '../../src/components/ui/screen';
import { SText } from '../../src/components/ui/s-text';
import { UploadTree } from '../../src/models/upload-tree';
import { useActivity } from '../../src/stores/use-activity';
import { colors, radii, spacing } from '../../src/theme';

export default function ActivityScreen() {
  const { t } = useTranslation();
  const queue = useActivity((s) => s.queue);
  const recentDone = useActivity((s) => s.recentDone);
  const dismissDone = useActivity((s) => s.dismissDone);
  const clearDone = useActivity((s) => s.clearDone);
  const rows: { tree: UploadTree; done: boolean }[] = [
    ...queue.map((tree) => ({ tree, done: false })),
    ...recentDone.map((tree) => ({ tree, done: true })),
  ];

  return (
    <Screen bottomInset>
      <Header
        title={t('activity.title')}
        right={
          recentDone.length > 0 ? (
            <SButton
              label={t('activity.clearDone')}
              variant="secondary"
              compact
              onPress={clearDone}
            />
          ) : undefined
        }
      />
      <FlatList
        data={rows}
        keyExtractor={(row) => row.tree.root.id}
        renderItem={({ item }) =>
          item.done ? (
            <DoneCard tree={item.tree} onDismiss={() => dismissDone(item.tree.root.id)} />
          ) : (
            <ActivityCard tree={item.tree} />
          )
        }
        contentContainerStyle={{ padding: spacing.lg, gap: spacing.md, flexGrow: 1 }}
        ListEmptyComponent={
          <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
            <SText tone="textSecondary">{t('activity.empty')}</SText>
          </View>
        }
      />
      <View
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'center',
          gap: spacing.xs,
          padding: spacing.md,
        }}
      >
        <View
          style={{ width: 6, height: 6, borderRadius: radii.pill, backgroundColor: colors.success }}
        />
        <SText variant="small" tone="textSecondary">
          {t('activity.realtime')}
        </SText>
      </View>
    </Screen>
  );
}
