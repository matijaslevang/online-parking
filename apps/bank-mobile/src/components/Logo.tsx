import { StyleSheet, Text, View } from 'react-native';

import { colors } from '../theme';

type LogoProps = {
  size?: number;
  inverted?: boolean;
  showName?: boolean;
};

export function Logo({ size = 40, inverted = false, showName = false }: LogoProps) {
  const markColor = inverted ? colors.surface : colors.accent;
  const letterColor = inverted ? colors.accent : colors.surface;
  const nameColor = inverted ? colors.surface : colors.text;

  return (
    <View style={styles.row}>
      <View style={[styles.mark, { width: size, height: size, borderRadius: size * 0.28, backgroundColor: markColor }]}>
        <Text style={[styles.letter, { fontSize: size * 0.62, color: letterColor }]}>B</Text>
        <View style={[styles.stripe, { height: size * 0.1, backgroundColor: letterColor }]} />
      </View>
      {showName && <Text style={[styles.name, { fontSize: size * 0.6, color: nameColor }]}>Bank</Text>}
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  mark: {
    alignItems: 'center',
    justifyContent: 'center',
    overflow: 'hidden',
  },
  letter: {
    fontWeight: '800',
  },
  stripe: {
    position: 'absolute',
    bottom: 0,
    left: 0,
    right: 0,
    opacity: 0.35,
  },
  name: {
    fontWeight: '700',
    letterSpacing: 0.5,
  },
});
