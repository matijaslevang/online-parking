import Ionicons from '@expo/vector-icons/Ionicons';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { payQRCode, SessionExpiredError } from '../api/qr';
import { useAuth } from '../auth/AuthContext';
import { colors } from '../theme';

type PaymentParams = {
  qrCode?: string;
  paymentId?: string;
  recipientName?: string;
  recipientAccount?: string;
  amountRsd?: string;
  paymentCode?: string;
  purpose?: string;
  reference?: string;
};

export default function PaymentScreen() {
  const params = useLocalSearchParams<PaymentParams>();
  const { accessToken, logOut } = useAuth();
  // A scanned payment must be paid exactly as the merchant created it, so its fields cannot be changed.
  const qrCode = params.qrCode;
  const fromQRCode = qrCode !== undefined;
  const [paying, setPaying] = useState(false);

  const [recipientName, setRecipientName] = useState(params.recipientName ?? '');
  const [recipientAccount, setRecipientAccount] = useState(params.recipientAccount ?? '');
  const [amountRsd, setAmountRsd] = useState(params.amountRsd ?? '');
  const [paymentCode, setPaymentCode] = useState(params.paymentCode ?? '');
  const [purpose, setPurpose] = useState(params.purpose ?? '');
  const [reference, setReference] = useState(params.reference ?? '');

  const requiredFilled = recipientName !== '' && recipientAccount !== '' && amountRsd !== '' && paymentCode !== '';

  function handlePay() {
    if (!qrCode || !accessToken) {
      Alert.alert('Pay', 'Only payments scanned from an IPS QR code can be paid for now.');
      return;
    }
    Alert.alert('Confirm payment', `Pay ${amountRsd} RSD to ${recipientName}?`, [
      { text: 'Cancel', style: 'cancel' },
      { text: 'Pay', onPress: () => pay(qrCode, accessToken) },
    ]);
  }

  async function pay(code: string, token: string) {
    setPaying(true);
    try {
      const payment = await payQRCode(code, token);
      Alert.alert('Payment successful', `${payment.amountRsd} RSD paid to ${recipientName}.`, [
        { text: 'OK', onPress: () => router.dismissTo('/') },
      ]);
    } catch (error) {
      if (error instanceof SessionExpiredError) {
        Alert.alert('Logged out', error.message);
        logOut();
        return;
      }
      const message = error instanceof Error ? error.message : 'The payment failed.';
      Alert.alert('Payment failed', message);
    } finally {
      setPaying(false);
    }
  }

  return (
    <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
        {fromQRCode && (
          <View style={styles.notice}>
            <Ionicons name="checkmark-circle" size={20} color={colors.success} />
            <Text style={styles.noticeText}>Filled from the scanned IPS QR code and cannot be changed.</Text>
          </View>
        )}

        <Text style={styles.sectionTitle}>Recipient</Text>
        <View style={styles.section}>
          <Field
            label="Name"
            placeholder="Recipient name"
            value={recipientName}
            onChange={setRecipientName}
            editable={!fromQRCode}
            required
          />
          <Field
            label="Account number"
            placeholder="18 digits"
            value={recipientAccount}
            onChange={setRecipientAccount}
            editable={!fromQRCode}
            keyboardType="number-pad"
            required
          />
        </View>

        <Text style={styles.sectionTitle}>Payment details</Text>
        <View style={styles.section}>
          <Field
            label="Amount"
            placeholder="0,00"
            value={amountRsd}
            onChange={setAmountRsd}
            editable={!fromQRCode}
            keyboardType="decimal-pad"
            suffix="RSD"
            required
          />
          <Field
            label="Payment code"
            placeholder="e.g. 289"
            value={paymentCode}
            onChange={setPaymentCode}
            editable={!fromQRCode}
            keyboardType="number-pad"
            required
          />
          <Field
            label="Purpose"
            placeholder="Purpose of payment"
            value={purpose}
            onChange={setPurpose}
            editable={!fromQRCode}
          />
          <Field
            label="Reference number"
            placeholder="Optional"
            value={reference}
            onChange={setReference}
            editable={!fromQRCode}
          />
        </View>
      </ScrollView>

      <SafeAreaView edges={['bottom']} style={styles.footer}>
        <Pressable
          style={({ pressed }) => [
            styles.button,
            pressed && styles.buttonPressed,
            (!requiredFilled || paying) && styles.buttonDisabled,
          ]}
          onPress={handlePay}
          disabled={!requiredFilled || paying}
        >
          {paying ? (
            <ActivityIndicator color={colors.surface} />
          ) : (
            <Text style={styles.buttonText}>{amountRsd ? `Pay ${amountRsd} RSD` : 'Pay'}</Text>
          )}
        </Pressable>
      </SafeAreaView>
    </KeyboardAvoidingView>
  );
}

type FieldProps = {
  label: string;
  placeholder: string;
  value: string;
  onChange: (value: string) => void;
  editable: boolean;
  required?: boolean;
  suffix?: string;
  keyboardType?: 'default' | 'number-pad' | 'decimal-pad';
};

function Field({
  label,
  placeholder,
  value,
  onChange,
  editable,
  required = false,
  suffix,
  keyboardType = 'default',
}: FieldProps) {
  const [focused, setFocused] = useState(false);

  return (
    <View style={styles.field}>
      <Text style={styles.label}>
        {label}
        {required && <Text style={styles.required}> *</Text>}
      </Text>
      <View style={[styles.input, focused && styles.inputFocused, !editable && styles.inputReadOnly]}>
        <TextInput
          style={styles.inputText}
          value={value}
          onChangeText={onChange}
          placeholder={placeholder}
          placeholderTextColor={colors.disabled}
          editable={editable}
          keyboardType={keyboardType}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
        />
        {suffix && <Text style={styles.suffix}>{suffix}</Text>}
        {!editable && <Ionicons name="lock-closed" size={16} color={colors.textMuted} />}
      </View>
    </View>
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
  notice: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    backgroundColor: colors.successLight,
    borderRadius: 12,
    padding: 14,
    marginBottom: 8,
  },
  noticeText: {
    flex: 1,
    color: colors.success,
  },
  sectionTitle: {
    marginTop: 16,
    marginBottom: 12,
    fontSize: 13,
    fontWeight: '600',
    color: colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 0.8,
  },
  section: {
    backgroundColor: colors.surface,
    borderRadius: 16,
    padding: 16,
    gap: 16,
  },
  field: {
    gap: 6,
  },
  label: {
    fontSize: 14,
    fontWeight: '500',
    color: colors.text,
  },
  required: {
    color: colors.accent,
  },
  input: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    borderColor: colors.border,
    borderWidth: 1,
    borderRadius: 10,
    paddingHorizontal: 14,
    backgroundColor: colors.surface,
  },
  inputFocused: {
    borderColor: colors.accent,
  },
  inputReadOnly: {
    backgroundColor: colors.background,
  },
  inputText: {
    flex: 1,
    paddingVertical: 12,
    fontSize: 16,
    color: colors.text,
  },
  suffix: {
    color: colors.textMuted,
    fontWeight: '600',
  },
  footer: {
    paddingHorizontal: 24,
    paddingTop: 12,
    paddingBottom: 12,
    backgroundColor: colors.surface,
    borderTopColor: colors.border,
    borderTopWidth: StyleSheet.hairlineWidth,
  },
  button: {
    backgroundColor: colors.accent,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
  },
  buttonPressed: {
    backgroundColor: colors.accentPressed,
  },
  buttonDisabled: {
    backgroundColor: colors.disabled,
  },
  buttonText: {
    color: colors.surface,
    fontSize: 16,
    fontWeight: '600',
  },
});
