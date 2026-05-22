<template>
  <view class="container">
    <view class="tip-card">
      <view class="tip-icon">🔐</view>
      <view class="tip-content">
        <view class="tip-title">实名认证</view>
        <view class="tip-desc">认证通过后即可接单，信息仅用于平台审核，严格保密</view>
      </view>
    </view>

    <view v-if="verifyStatus" class="status-banner" :class="'status-' + verifyStatus" @tap="goStatusPage">
      <view class="status-icon">{{ statusConfig[verifyStatus]?.icon }}</view>
      <view class="status-info">
        <view class="status-title">{{ statusConfig[verifyStatus]?.title }}</view>
        <view class="status-desc">{{ statusConfig[verifyStatus]?.desc }}</view>
      </view>
    </view>

    <view v-if="verifyStatus === 'rejected' && rejectReason" class="reject-reason">
      <view class="reject-label">拒绝原因：</view>
      <view class="reject-text">{{ rejectReason }}</view>
    </view>

    <view class="form-card">
      <view class="form-title">基本信息</view>

      <view class="form-item">
        <view class="form-label required">真实姓名</view>
        <input
          class="form-input"
          v-model="form.realName"
          placeholder="请输入真实姓名"
          :disabled="verifyStatus === 'approved'"
        />
      </view>

      <view class="form-item">
        <view class="form-label required">身份证号</view>
        <input
          class="form-input"
          v-model="form.idCard"
          placeholder="请输入18位身份证号码"
          maxlength="18"
          :disabled="verifyStatus === 'approved'"
        />
      </view>
    </view>

    <view class="form-card">
      <view class="form-title">证件照片</view>
      <view class="form-desc">请上传清晰的身份证照片，确保四角完整、信息清晰可读</view>

      <view class="upload-row">
        <view class="upload-item" @tap="uploadImage('front')" v-if="verifyStatus !== 'approved'">
          <view v-if="form.idCardFront" class="upload-preview">
            <image :src="form.idCardFront" mode="aspectFill" class="preview-img" @tap.stop="previewImage(form.idCardFront)" />
            <view class="upload-remove" @tap.stop="form.idCardFront = ''">×</view>
          </view>
          <view v-else class="upload-placeholder">
            <view class="upload-icon">📷</view>
            <view class="upload-text">身份证正面</view>
            <view class="upload-hint">人像面</view>
          </view>
        </view>
        <view class="upload-item readonly" v-else>
          <image v-if="form.idCardFront" :src="form.idCardFront" mode="aspectFill" class="preview-img" @tap="previewImage(form.idCardFront)" />
          <view v-else class="upload-placeholder"><view class="upload-text">未上传</view></view>
        </view>

        <view class="upload-item" @tap="uploadImage('back')" v-if="verifyStatus !== 'approved'">
          <view v-if="form.idCardBack" class="upload-preview">
            <image :src="form.idCardBack" mode="aspectFill" class="preview-img" @tap.stop="previewImage(form.idCardBack)" />
            <view class="upload-remove" @tap.stop="form.idCardBack = ''">×</view>
          </view>
          <view v-else class="upload-placeholder">
            <view class="upload-icon">📷</view>
            <view class="upload-text">身份证背面</view>
            <view class="upload-hint">国徽面</view>
          </view>
        </view>
        <view class="upload-item readonly" v-else>
          <image v-if="form.idCardBack" :src="form.idCardBack" mode="aspectFill" class="preview-img" @tap="previewImage(form.idCardBack)" />
          <view v-else class="upload-placeholder"><view class="upload-text">未上传</view></view>
        </view>
      </view>
    </view>

    <view class="privacy-notice">
      <text class="privacy-icon">🔒</text>
      <text class="privacy-text">您的身份证信息受到严格加密保护，仅用于实名认证审核，不会对外披露</text>
    </view>

    <view class="btn-wrap" v-if="verifyStatus !== 'approved'">
      <button
        class="submit-btn"
        :class="{ loading: submitting }"
        :disabled="submitting"
        @tap="handleSubmit"
      >
        {{ submitting ? '提交中...' : (verifyStatus === 'rejected' ? '重新提交认证' : '提交认证申请') }}
      </button>
    </view>

    <view class="approved-notice" v-if="verifyStatus === 'approved'">
      <text>✅ 认证已通过，您可以接单了！</text>
      <navigator url="/pages/index/index" open-type="switchTab" class="go-order">去浏览商单 →</navigator>
    </view>
  </view>
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { reactive, ref } from 'vue'
import { api } from '../../utils/request'

const verifyStatus = ref<string>('')
const rejectReason = ref<string>('')
const submitting = ref(false)

const form = reactive({
  realName: '',
  idCard: '',
  idCardFront: '',
  idCardBack: '',
})

const statusConfig: Record<string, { icon: string; title: string; desc: string }> = {
  pending: {
    icon: '⏳',
    title: '审核中',
    desc: '材料已提交，平台将在1-3个工作日内完成审核',
  },
  approved: {
    icon: '✅',
    title: '认证已通过',
    desc: '恭喜！您已完成实名认证，可以接单了',
  },
  rejected: {
    icon: '❌',
    title: '认证被拒绝',
    desc: '请根据拒绝原因修改后重新提交',
  },
}

async function loadProfile() {
  try {
    const res: any = await api.getBloggerProfile()
    if (res.data) {
      const p = res.data
      verifyStatus.value = p.verify_status || ''
      rejectReason.value = p.reject_reason || ''
      form.realName = p.real_name || ''
      form.idCard = p.id_card || ''
      form.idCardFront = p.id_card_front || ''
      form.idCardBack = p.id_card_back || ''
    }
  } catch {}
}

function uploadImage(side: 'front' | 'back') {
  if (verifyStatus.value === 'approved') return
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: (res) => {
      const tempPath = res.tempFilePaths[0]
      uploadToServer(tempPath, side)
    },
  })
}

async function uploadToServer(filePath: string, side: 'front' | 'back') {
  uni.showLoading({ title: '上传中...' })
  setTimeout(() => {
    uni.hideLoading()
    if (side === 'front') {
      form.idCardFront = filePath
    } else {
      form.idCardBack = filePath
    }
    uni.showToast({ title: '上传成功', icon: 'success' })
  }, 800)
}

function previewImage(url: string) {
  const urls = [form.idCardFront, form.idCardBack].filter(Boolean)
  uni.previewImage({ urls, current: url })
}

function validateIdCard(id: string): boolean {
  return /^\d{17}[\dXx]$/.test(id)
}

function goStatusPage() {
  if (verifyStatus.value) {
    uni.navigateTo({ url: '/pages/blogger/verify-status' })
  }
}

async function handleSubmit() {
  if (!form.realName.trim()) {
    uni.showToast({ title: '请填写真实姓名', icon: 'none' })
    return
  }
  if (!validateIdCard(form.idCard)) {
    uni.showToast({ title: '请输入正确的身份证号', icon: 'none' })
    return
  }
  if (!form.idCardFront) {
    uni.showToast({ title: '请上传身份证正面照片', icon: 'none' })
    return
  }
  if (!form.idCardBack) {
    uni.showToast({ title: '请上传身份证背面照片', icon: 'none' })
    return
  }

  submitting.value = true
  try {
    await api.submitVerification({
      real_name: form.realName,
      id_card: form.idCard,
      id_card_front: form.idCardFront,
      id_card_back: form.idCardBack,
    })
    verifyStatus.value = 'pending'
    rejectReason.value = ''
    uni.showModal({
      title: '提交成功',
      content: '您的认证材料已提交，平台将在1-3个工作日内审核，请耐心等待。',
      showCancel: false,
      success: () => {
        uni.navigateTo({ url: '/pages/blogger/verify-status' })
      },
    })
  } catch (e: any) {
    uni.showToast({ title: '提交失败，请重试', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

onShow(loadProfile)
</script>

<style scoped>
.container {
  min-height: 100vh;
  background: #f5f7fa;
  padding: 24rpx;
  padding-bottom: 60rpx;
}
.tip-card {
  display: flex;
  align-items: center;
  gap: 20rpx;
  background: linear-gradient(135deg, #667eea, #764ba2);
  border-radius: 20rpx;
  padding: 30rpx;
  margin-bottom: 24rpx;
}
.tip-icon { font-size: 56rpx; }
.tip-title { font-size: 32rpx; font-weight: 700; color: #fff; margin-bottom: 8rpx; }
.tip-desc { font-size: 24rpx; color: rgba(255,255,255,0.85); line-height: 1.5; }
.status-banner {
  display: flex;
  align-items: center;
  gap: 20rpx;
  border-radius: 16rpx;
  padding: 24rpx 28rpx;
  margin-bottom: 20rpx;
}
.status-pending { background: #fff7e6; border: 2rpx solid #ffd591; }
.status-approved { background: #f6ffed; border: 2rpx solid #b7eb8f; }
.status-rejected { background: #fff2f0; border: 2rpx solid #ffccc7; }
.status-icon { font-size: 48rpx; }
.status-title { font-size: 30rpx; font-weight: 600; margin-bottom: 6rpx; }
.status-pending .status-title { color: #d46b08; }
.status-approved .status-title { color: #389e0d; }
.status-rejected .status-title { color: #cf1322; }
.status-desc { font-size: 24rpx; color: #595959; }
.reject-reason {
  background: #fff2f0;
  border-radius: 12rpx;
  padding: 20rpx 24rpx;
  margin-bottom: 20rpx;
  display: flex;
  gap: 10rpx;
}
.reject-label { font-size: 26rpx; color: #cf1322; font-weight: 600; white-space: nowrap; }
.reject-text { font-size: 26rpx; color: #595959; line-height: 1.6; }
.form-card {
  background: #fff;
  border-radius: 20rpx;
  padding: 32rpx;
  margin-bottom: 24rpx;
  box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06);
}
.form-title {
  font-size: 30rpx;
  font-weight: 700;
  color: #303133;
  margin-bottom: 6rpx;
}
.form-desc {
  font-size: 24rpx;
  color: #909399;
  margin-bottom: 24rpx;
  line-height: 1.5;
}
.form-item { margin-top: 28rpx; }
.form-label {
  font-size: 28rpx;
  color: #303133;
  margin-bottom: 12rpx;
  font-weight: 500;
}
.form-label.required::before {
  content: '*';
  color: #f56c6c;
  margin-right: 6rpx;
}
.form-input {
  width: 100%;
  height: 88rpx;
  background: #f5f7fa;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
  color: #303133;
  box-sizing: border-box;
  border: 2rpx solid transparent;
}
.form-input:focus { border-color: #764ba2; background: #fafafa; }
.upload-row {
  display: flex;
  gap: 24rpx;
  margin-top: 24rpx;
}
.upload-item {
  flex: 1;
  height: 200rpx;
  border-radius: 16rpx;
  overflow: hidden;
  position: relative;
}
.upload-placeholder {
  width: 100%;
  height: 100%;
  background: #f5f7fa;
  border: 2rpx dashed #d9d9d9;
  border-radius: 16rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8rpx;
}
.upload-icon { font-size: 48rpx; }
.upload-text { font-size: 26rpx; color: #606266; font-weight: 500; }
.upload-hint { font-size: 22rpx; color: #909399; }
.upload-preview { position: relative; width: 100%; height: 100%; }
.preview-img { width: 100%; height: 100%; border-radius: 16rpx; }
.upload-remove {
  position: absolute;
  top: 8rpx;
  right: 8rpx;
  width: 44rpx;
  height: 44rpx;
  background: rgba(0,0,0,0.5);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 28rpx;
  line-height: 44rpx;
  text-align: center;
}
.privacy-notice {
  display: flex;
  align-items: flex-start;
  gap: 12rpx;
  padding: 0 8rpx;
  margin-bottom: 32rpx;
}
.privacy-icon { font-size: 28rpx; flex-shrink: 0; }
.privacy-text { font-size: 24rpx; color: #909399; line-height: 1.6; }
.btn-wrap { padding: 0 8rpx; }
.submit-btn {
  width: 100%;
  height: 96rpx;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 48rpx;
  border: none;
  letter-spacing: 2rpx;
}
.submit-btn.loading { opacity: 0.7; }
.submit-btn::after { border: none; }
.approved-notice {
  text-align: center;
  padding: 24rpx;
  font-size: 30rpx;
  color: #389e0d;
}
.go-order {
  display: block;
  margin-top: 16rpx;
  font-size: 28rpx;
  color: #764ba2;
}
</style>
