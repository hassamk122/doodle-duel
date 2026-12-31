import { useState, type FormEvent } from 'react';
import { Link, Navigate, useNavigate } from 'react-router-dom';
import { ApiError } from '../../api/client';
import { Button } from '../../components/Button/Button';
import { Icon } from '../../components/Icon/Icon';
import { Logo } from '../../components/Logo/Logo';
import { useDocumentTitle } from '../../hooks/useDocumentTitle';
import { useAuth } from './useAuth';
import styles from './AuthPage.module.css';

function EyeIcon({ open }: { open: boolean }) {
  if (open) {
    return (
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
        <path d="M17.94 17.94A10.07 10.07 0 0112 20c-7 0-11-8-11-8a18.45 18.45 0 015.06-5.94M9.9 4.24A9.12 9.12 0 0112 4c7 0 11 8 11 8a18.5 18.5 0 01-2.16 3.19m-6.72-1.07a3 3 0 11-4.24-4.24" />
        <line x1="1" y1="1" x2="23" y2="23" />
      </svg>
    );
  }
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
      <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  );
}

export function SignupPage() {
  useDocumentTitle('DoodleDuel — Create Account');

  const { register, status } = useAuth();
  const navigate = useNavigate();

  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  if (status === 'authenticated') {
    return <Navigate to="/" replace />;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setErrorMessage(null);
    setFieldErrors({});

    const nextErrors: Record<string, string> = {};
    const trimmedUsername = username.trim();
    const trimmedEmail = email.trim();

    if (!trimmedUsername) {
      nextErrors.username = 'Artist name is required';
    } else if (trimmedUsername.length < 3) {
      nextErrors.username = 'Artist name must be at least 3 characters';
    }

    if (!trimmedEmail) {
      nextErrors.email = 'Email is required';
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedEmail)) {
      nextErrors.email = 'Please enter a valid email address';
    }

    if (!password) {
      nextErrors.password = 'Password is required';
    } else if (password.length < 8) {
      nextErrors.password = 'Password must be at least 8 characters';
    }

    if (confirmPassword !== password) {
      nextErrors.confirmPassword = 'Passwords do not match';
    }

    if (Object.keys(nextErrors).length > 0) {
      setFieldErrors(nextErrors);
      return;
    }

    setSubmitting(true);
    try {
      await register({
        username: trimmedUsername,
        email: trimmedEmail,
        password,
      });
      navigate('/', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) {
          setErrorMessage('An artist with that name or email already exists.');
        } else if (err.fieldErrors) {
          setFieldErrors(err.fieldErrors);
        } else {
          setErrorMessage(err.message);
        }
      } else {
        setErrorMessage('Unable to connect to the server. Please try again.');
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className={styles.page}>
      <div className={styles.brandWrap}>
        <Logo to="/login" />
      </div>

      <section className={styles.card} aria-labelledby="signup-heading">
        <h1 id="signup-heading" className={styles.heading}>
          Join DoodleDuel!
        </h1>
        <p className={styles.subtitle}>
          Create your artist account to battle in 1v1 drawing duels and climb the leaderboard.
        </p>

        {errorMessage && (
          <div className={styles.errorBanner} role="alert">
            {errorMessage}
          </div>
        )}

        <form className={styles.form} onSubmit={handleSubmit} noValidate>
          <div className={styles.field}>
            <div className={styles.labelRow}>
              <label htmlFor="signup-username" className={styles.label}>
                Artist Name
              </label>
            </div>
            <div className={styles.inputWrap}>
              <input
                id="signup-username"
                type="text"
                autoComplete="username"
                placeholder="Leo_Draws"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                className={
                  fieldErrors.username
                    ? `${styles.input} ${styles.inputInvalid}`
                    : styles.input
                }
                aria-invalid={Boolean(fieldErrors.username)}
                aria-describedby={
                  fieldErrors.username ? 'signup-username-error' : undefined
                }
              />
            </div>
            {fieldErrors.username && (
              <p id="signup-username-error" className={styles.fieldError}>
                {fieldErrors.username}
              </p>
            )}
          </div>

          <div className={styles.field}>
            <div className={styles.labelRow}>
              <label htmlFor="signup-email" className={styles.label}>
                Parent Email
              </label>
            </div>
            <div className={styles.inputWrap}>
              <input
                id="signup-email"
                type="email"
                autoComplete="email"
                placeholder="leo@doodleduel.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className={
                  fieldErrors.email
                    ? `${styles.input} ${styles.inputInvalid}`
                    : styles.input
                }
                aria-invalid={Boolean(fieldErrors.email)}
                aria-describedby={fieldErrors.email ? 'signup-email-error' : undefined}
              />
            </div>
            {fieldErrors.email && (
              <p id="signup-email-error" className={styles.fieldError}>
                {fieldErrors.email}
              </p>
            )}
          </div>

          <div className={styles.field}>
            <div className={styles.labelRow}>
              <label htmlFor="signup-password" className={styles.label}>
                Password
              </label>
            </div>
            <div className={styles.inputWrap}>
              <input
                id="signup-password"
                type={showPassword ? 'text' : 'password'}
                autoComplete="new-password"
                placeholder="At least 8 characters"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className={
                  fieldErrors.password
                    ? `${styles.input} ${styles.passwordInput} ${styles.inputInvalid}`
                    : `${styles.input} ${styles.passwordInput}`
                }
                aria-invalid={Boolean(fieldErrors.password)}
                aria-describedby={
                  fieldErrors.password ? 'signup-password-error' : undefined
                }
              />
              <button
                type="button"
                className={styles.eyeToggle}
                onClick={() => setShowPassword((prev) => !prev)}
                aria-label={showPassword ? 'Hide password' : 'Show password'}
              >
                <EyeIcon open={showPassword} />
              </button>
            </div>
            {fieldErrors.password && (
              <p id="signup-password-error" className={styles.fieldError}>
                {fieldErrors.password}
              </p>
            )}
          </div>

          <div className={styles.field}>
            <div className={styles.labelRow}>
              <label htmlFor="signup-confirm-password" className={styles.label}>
                Confirm Password
              </label>
            </div>
            <div className={styles.inputWrap}>
              <input
                id="signup-confirm-password"
                type={showPassword ? 'text' : 'password'}
                autoComplete="new-password"
                placeholder="Re-enter your password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                className={
                  fieldErrors.confirmPassword
                    ? `${styles.input} ${styles.inputInvalid}`
                    : styles.input
                }
                aria-invalid={Boolean(fieldErrors.confirmPassword)}
                aria-describedby={
                  fieldErrors.confirmPassword
                    ? 'signup-confirm-password-error'
                    : undefined
                }
              />
            </div>
            {fieldErrors.confirmPassword && (
              <p id="signup-confirm-password-error" className={styles.fieldError}>
                {fieldErrors.confirmPassword}
              </p>
            )}
          </div>

          <Button
            type="submit"
            variant="primary"
            label={submitting ? 'Creating Account...' : 'Create Artist Account'}
            icon={<Icon name="brush" size="sm" tone="white" />}
            className={styles.submitBtn}
            disabled={submitting}
          />
        </form>

        <hr className={styles.divider} />

        <p className={styles.footerText}>
          Already an artist?{' '}
          <Link to="/login" className={styles.footerLink}>
            Log in
          </Link>
        </p>
      </section>
    </div>
  );
}
