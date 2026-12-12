import React, { useState } from 'react';
import { Pressable, View } from 'react-native';
import { useTranslation } from 'react-i18next';
import { colors, radii, spacing } from '../../theme';
import { openAuthor, splitAuthors } from '../../services/library-search';
import { SIcon } from '../ui/s-icon';
import { SSheet } from '../ui/s-sheet';
import { SText } from '../ui/s-text';

interface Props {
  author: string;
  /** Open Library key, used only when there is a single author. */
  authorKey?: string;
  /** Called before leaving the screen, e.g. to close the sheet the link is in. */
  onOpen?: () => void;
}

/** The author line of a book: opens the author's books, or asks which one when there are several. */
export function AuthorLink({ author, authorKey, onOpen }: Props) {
  const { t } = useTranslation();
  const [picking, setPicking] = useState(false);
  const names = splitAuthors(author);

  const open = (name: string, key?: string) => {
    setPicking(false);
    onOpen?.();
    openAuthor(name, key);
  };

  const onPress = () => {
    if (names.length === 1) open(names[0], authorKey || undefined);
    else if (names.length > 1) setPicking(true);
  };

  return (
    <>
      <Pressable
        onPress={onPress}
        hitSlop={6}
        accessibilityRole="link"
        accessibilityLabel={t('authorWorks.openAuthor', { name: author })}
        style={({ pressed }) => ({ alignSelf: 'flex-start', opacity: pressed ? 0.6 : 1 })}
      >
        <SText variant="small" tone="info" numberOfLines={1}>
          {author}
        </SText>
      </Pressable>
      <SSheet
        visible={picking}
        title={t('authorWorks.pickAuthor')}
        onClose={() => setPicking(false)}
      >
        <View style={{ gap: spacing.xxs }}>
          {names.map((name) => (
            <Pressable
              key={name}
              onPress={() => open(name)}
              accessibilityRole="button"
              android_ripple={{ color: colors.ripple }}
              style={{
                flexDirection: 'row',
                alignItems: 'center',
                gap: spacing.sm,
                paddingVertical: spacing.sm,
                paddingHorizontal: spacing.xs,
                borderRadius: radii.md,
              }}
            >
              <SIcon name="person" size={20} color={colors.textSecondary} />
              <SText variant="label" style={{ flex: 1 }} numberOfLines={1}>
                {name}
              </SText>
              <SIcon name="chevron_right" size={20} color={colors.textSecondary} />
            </Pressable>
          ))}
        </View>
      </SSheet>
    </>
  );
}
