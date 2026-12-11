import { router } from 'expo-router';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { MenuRow } from '../../components/MenuRow';
import { colors } from '../../theme';

export default function PaymentsScreen() {
  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <Text style={styles.sectionTitle}>New payment</Text>
      <View style={styles.menu}>
        <MenuRow
          icon="qr-code-outline"
          title="IPS scan and pay"
          description="Scan a QR code to fill the payment"
          onPress={() => router.push('/scan')}
        />
        <View style={styles.divider} />
        <MenuRow
          icon="create-outline"
          title="Payment order"
          description="Enter the payment details yourself"
          onPress={() => router.push('/payment')}
        />
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    padding: 24,
  },
  sectionTitle: {
    marginBottom: 12,
    fontSize: 13,
    fontWeight: '600',
    color: colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 0.8,
  },
  menu: {
    borderRadius: 16,
    overflow: 'hidden',
  },
  divider: {
    height: StyleSheet.hairlineWidth,
    backgroundColor: colors.border,
    marginLeft: 70,
  },
});
