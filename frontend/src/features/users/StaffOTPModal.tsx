import React, { useEffect, useRef, useState } from 'react';
import { Modal } from '../../components/ui/Modal';
import { Button } from '../../components/ui/Button';
import { adminApi } from '../../services/endpoints';
import { OTPChallenge } from '../../types';
import { MailCheck, RefreshCw, ShieldCheck, CheckCircle2 } from 'lucide-react';

interface StaffOTPModalProps {
  isOpen: boolean;
  challenge: OTPChallenge | null;
  onClose: () => void;
  onVerified: () => void;
}

export const StaffOTPModal: React.FC<StaffOTPModalProps> = ({
  isOpen,
  challenge,
  onClose,
  onVerified,
}) => {
  const [digits, setDigits] = useState<string[]>(['', '', '', '', '', '']);
  const [activeChallenge, setActiveChallenge] = useState<OTPChallenge | null>(challenge);
  const [expiryLeft, setExpiryLeft] = useState<number>(300);
  const [cooldownLeft, setCooldownLeft] = useState<number>(60);
  const [isVerifying, setIsVerifying] = useState(false);
  const [isResending, setIsResending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [verified, setVerified] = useState(false);
  const inputRefs = useRef<(HTMLInputElement | null)[]>([]);

  useEffect(() => {
    if (isOpen && challenge) {
      setActiveChallenge(challenge);
      setExpiryLeft(challenge.expires_in_seconds || 300);
      setCooldownLeft(challenge.resend_cooldown_seconds || 60);
      setDigits(['', '', '', '', '', '']);
      setError(null);
      setVerified(false);
      setTimeout(() => inputRefs.current[0]?.focus(), 100);
    }
  }, [isOpen, challenge]);

  useEffect(() => {
    if (!isOpen || verified) return;
    const timer = setInterval(() => {
      setExpiryLeft((prev) => (prev > 0 ? prev - 1 : 0));
      setCooldownLeft((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);
    return () => clearInterval(timer);
  }, [isOpen, verified]);

  const handleChange = (index: number, value: string) => {
    const clean = value.replace(/\D/g, '');
    if (!clean) {
      const next = [...digits];
      next[index] = '';
      setDigits(next);
      return;
    }
    if (clean.length > 1) {
      const next = [...digits];
      for (let i = 0; i < 6 && i < clean.length; i++) {
        next[i] = clean[i];
      }
      setDigits(next);
      const focusIdx = Math.min(clean.length, 5);
      inputRefs.current[focusIdx]?.focus();
      return;
    }
    const next = [...digits];
    next[index] = clean;
    setDigits(next);
    if (index < 5) {
      inputRefs.current[index + 1]?.focus();
    }
  };

  const handleKeyDown = (index: number, e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Backspace' && !digits[index] && index > 0) {
      inputRefs.current[index - 1]?.focus();
    }
  };

  const handlePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault();
    const pasted = e.clipboardData.getData('text').replace(/\D/g, '').slice(0, 6);
    if (!pasted) return;
    const next = ['', '', '', '', '', ''];
    for (let i = 0; i < pasted.length; i++) {
      next[i] = pasted[i];
    }
    setDigits(next);
    inputRefs.current[Math.min(pasted.length, 5)]?.focus();
  };

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeChallenge) return;
    const otp = digits.join('');
    if (otp.length !== 6) {
      setError('Please enter the complete 6-digit verification code.');
      return;
    }

    setIsVerifying(true);
    setError(null);
    try {
      await adminApi.verifyStaffOTP({
        verification_id: activeChallenge.verification_id,
        email: activeChallenge.email,
        otp,
      });
      setVerified(true);
      setTimeout(() => {
        onVerified();
        onClose();
      }, 1200);
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Invalid or expired verification code.');
    } finally {
      setIsVerifying(false);
    }
  };

  const handleResend = async () => {
    if (!activeChallenge || cooldownLeft > 0) return;
    setIsResending(true);
    setError(null);
    try {
      const res = await adminApi.resendStaffOTP({
        verification_id: activeChallenge.verification_id,
        email: activeChallenge.email,
      });
      if (res.data) {
        setActiveChallenge(res.data);
        setExpiryLeft(res.data.expires_in_seconds || 300);
        setCooldownLeft(res.data.resend_cooldown_seconds || 60);
        setDigits(['', '', '', '', '', '']);
        inputRefs.current[0]?.focus();
      }
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to resend verification code.');
    } finally {
      setIsResending(false);
    }
  };

  const formatTime = (secs: number) => {
    const m = Math.floor(secs / 60);
    const s = secs % 60;
    return `${m}:${s < 10 ? '0' : ''}${s}`;
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title="Verify Staff Email Address"
      maxWidth="md"
    >
      {verified ? (
        <div className="py-8 text-center space-y-3">
          <CheckCircle2 className="w-12 h-12 text-emerald-600 mx-auto" />
          <h3 className="text-lg font-semibold text-gray-900">Staff Account Activated</h3>
          <p className="text-sm text-gray-600">
            Email verification succeeded for <span className="font-medium">{activeChallenge?.email}</span>.
          </p>
        </div>
      ) : (
        <form onSubmit={handleVerify} className="space-y-5">
          <div className="flex items-start gap-3 p-3 rounded-lg bg-amber-50 border border-amber-200 text-sm text-amber-900">
            <MailCheck className="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
            <div>
              A 6-digit verification code has been sent to{' '}
              <span className="font-semibold">{activeChallenge?.email}</span>. Enter it below to activate the staff account.
            </div>
          </div>

          {error && (
            <div className="p-3 rounded-lg bg-red-50 border border-red-200 text-sm text-red-700">
              {error}
            </div>
          )}

          <div className="flex justify-center gap-2 sm:gap-3">
            {digits.map((digit, idx) => (
              <input
                key={idx}
                ref={(el) => { inputRefs.current[idx] = el; }}
                type="text"
                inputMode="numeric"
                maxLength={6}
                value={digit}
                onChange={(e) => handleChange(idx, e.target.value)}
                onKeyDown={(e) => handleKeyDown(idx, e)}
                onPaste={handlePaste}
                className="w-11 h-12 sm:w-12 sm:h-14 text-center text-xl font-bold border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-amber-500 focus:border-amber-500"
                aria-label={`OTP digit ${idx + 1}`}
              />
            ))}
          </div>

          <div className="flex items-center justify-between text-xs text-gray-500 px-1">
            <span>
              Code expires in:{' '}
              <strong className={expiryLeft === 0 ? 'text-red-600' : 'text-gray-800'}>
                {formatTime(expiryLeft)}
              </strong>
            </span>
            <button
              type="button"
              onClick={handleResend}
              disabled={cooldownLeft > 0 || isResending}
              className="inline-flex items-center gap-1 font-medium text-amber-700 hover:text-amber-800 disabled:text-gray-400 disabled:cursor-not-allowed"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${isResending ? 'animate-spin' : ''}`} />
              {cooldownLeft > 0 ? `Resend in ${cooldownLeft}s` : 'Resend OTP'}
            </button>
          </div>

          <div className="flex justify-end gap-2 pt-2 border-t border-gray-100">
            <Button type="button" variant="outline" onClick={onClose}>
              Verify Later
            </Button>
            <Button type="submit" disabled={isVerifying || expiryLeft === 0}>
              <ShieldCheck className="w-4 h-4 mr-1.5" />
              {isVerifying ? 'Verifying...' : 'Verify & Activate'}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  );
};
