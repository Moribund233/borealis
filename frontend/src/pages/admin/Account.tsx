import { useEffect, useState } from 'react';
import {
  User, Key, Check, X, Save,
} from 'lucide-react';
import {
  fetchAdminProfile, updateAdminProfile, changeAdminPassword,
} from '../../services/adminApi';
import type { AdminProfile } from '../../types/admin';
import { useI18n } from '../../i18n/LocaleProvider';

export default function Account() {
  const { t } = useI18n();
  const [profile, setProfile] = useState<AdminProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [oldPassword, setOldPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [profileMsg, setProfileMsg] = useState('');
  const [pwdMsg, setPwdMsg] = useState('');
  const [profileOk, setProfileOk] = useState(false);
  const [pwdOk, setPwdOk] = useState(false);

  useEffect(() => {
    fetchAdminProfile()
      .then(p => {
        setProfile(p);
        setUsername(p.username);
        setEmail(p.email);
      })
      .finally(() => setLoading(false));
  }, []);

  const handleProfileUpdate = async () => {
    setProfileMsg('');
    setProfileOk(false);
    try {
      await updateAdminProfile(username, email);
      setProfileMsg(t('account.profileUpdated'));
      setProfileOk(true);
    } catch (err) {
      setProfileMsg(err instanceof Error ? err.message : t('account.updateFailed'));
    }
  };

  const handlePasswordChange = async () => {
    setPwdMsg('');
    setPwdOk(false);
    try {
      await changeAdminPassword(oldPassword, newPassword);
      setPwdMsg(t('account.passwordChanged'));
      setPwdOk(true);
      setOldPassword('');
      setNewPassword('');
    } catch (err) {
      setPwdMsg(err instanceof Error ? err.message : t('account.changeFailed'));
    }
  };

  if (loading) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>;
  }

  return (
    <div className="w-full max-w-none space-y-6 fade-in">
      <div>
        <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
          whoami
        </h1>
        <div className="text-xs text-text-dim mt-1">
          <span className="text-purple">id</span> = <span className="text-green">{profile?.admin_id?.slice(0, 8)}</span>{' '}
          <span className="text-text-dim">|</span>{' '}
          <span className="text-purple">role</span> = <span className="text-yellow">{profile?.role}</span>
        </div>
      </div>

      {/* 资料与改密在大屏并排，避免两块窄卡片挤在左侧 */}
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5 items-start">
      {/* Profile */}
      <div className="bg-surface-2 border border-border rounded-lg p-5">
        <h2 className="text-sm font-bold text-text mb-4 flex items-center gap-2">
          <User className="w-4 h-4 text-cyan" /> Profile
        </h2>
        <div className="space-y-3">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.username')}</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={username}
              onChange={e => setUsername(e.target.value)}
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.email')}</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={email}
              onChange={e => setEmail(e.target.value)}
            />
          </div>
          <div className="flex items-center gap-3">
            <button
              onClick={handleProfileUpdate}
              className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer"
            >
              <Save className="w-3 h-3" /> Save
            </button>
            {profileMsg && (
              <span className={`flex items-center gap-1 text-[11px] ${profileOk ? 'text-green' : 'text-red'}`}>
                {profileOk ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
                {profileMsg}
              </span>
            )}
          </div>
        </div>
      </div>

      {/* Change Password */}
      <div className="bg-surface-2 border border-border rounded-lg p-5">
        <h2 className="text-sm font-bold text-text mb-4 flex items-center gap-2">
          <Key className="w-4 h-4 text-yellow" /> Change Password
        </h2>
        <div className="space-y-3">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.currentPassword')}</label>
            <input
              type="password"
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={oldPassword}
              onChange={e => setOldPassword(e.target.value)}
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.newPassword')}</label>
            <input
              type="password"
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={newPassword}
              onChange={e => setNewPassword(e.target.value)}
            />
          </div>
          <div className="flex items-center gap-3">
            <button
              onClick={handlePasswordChange}
              disabled={!oldPassword || !newPassword}
              className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-yellow/30 bg-yellow/10 text-yellow hover:bg-yellow/20 transition-all font-mono cursor-pointer disabled:opacity-50"
            >
              <Key className="w-3 h-3" /> Change
            </button>
            {pwdMsg && (
              <span className={`flex items-center gap-1 text-[11px] ${pwdOk ? 'text-green' : 'text-red'}`}>
                {pwdOk ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
                {pwdMsg}
              </span>
            )}
          </div>
        </div>
      </div>
      </div>
    </div>
  );
}
