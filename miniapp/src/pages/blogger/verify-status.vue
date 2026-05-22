<template>
  <view class="container">
    <view class="status-card" :class="`status-${verifyStatus || 'none'}`">
      <view class="status-icon">{{ currentStatus.icon }}</view>
      <view class="status-title">{{ currentStatus.title }}</view>
      <view class="status-desc">{{ currentStatus.desc }}</view>
      <view v-if="verifyStatus === 'rejected' && rejectReason" class="reason-box">
        <view class="reason-label">拒绝原因</view>
        <view class="reason-text">{{ rejectReason }}</view>
      </view>
    </view>

    <view class="info-card">
      <view class="section-title">认证信息</view>
      <view class="info-row">
        <text class="info-label">真实姓名</text>
        <text class="info-value">{{ profile.real_name || '未提交' }}</text>
      </view>
      <view class="info-row">
        <text class="info-label">身份证号</text>
        <text class="info-value">{{ maskedIdCard }}</text>
      </view>
    </view>

    <view class="actions">
      <button v-if="verifyStatus === 'rejected' || !verifyStatus" class="primary-btn" @tap="goVerify">{{ verifyStatus === 'rejected' ? '重新提交' : '去认证' }}</button>
      <button v-else-if="verifyStatus === 'pending'" class="secondary-btn" @tap="refreshStatus">刷新状态</button>
      <button v-else class="primary-btn" @tap="goProfile">完善博主资料</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/request'

const verifyStatus = ref('')
const rejectReason = ref('')
const profile = reactive<{ real_name?: string; id_card?: string }>({})

const statusMap: Record<string, { icon: string; title: string; desc: string }> = {
  none: { icon: '🪪', title: '尚未提交认证', desc: '提交实名信息后即可进入审核流程。' },
  pending: { icon: '⏳', title: '审核中', desc: '平台将在 1-3 个工作日内完成审核，请耐心等待。' },
  approved: { icon: '✅', title: '认证已通过', desc: '恭喜您，已完成实名认证，可以继续完善资料并开始接单。' },
  rejected: { icon: '❌', title: '认证未通过', desc: '请根据反馈信息修改后重新提交。' },
}

const currentStatus = computed(() => statusMap[verifyStatus.value || 'none'])
const maskedIdCard = computed(() => {
  const id = profile.id_card || ''
  if (!id) return '未提交'
  if (id.length < 8) return id
  return `${id.slice(0, 4)}**********${id.slice(-4)}`
})

async function loadStatus(showToast = false) {
  try {
    const res: any = await api.getBloggerProfile()
    const data = res.data || {}
    verifyStatus.value = data.verify_status || ''
    rejectReason.value = data.reject_reason || ''
    profile.real_name = data.real_name || ''
    profile.id_card = data.id_card || ''
    if (showToast) {
      uni.showToast({ title: '状态已更新', icon: 'success' })
    }
  } catch {
    if (showToast) {
      uni.showToast({ title: '刷新失败', icon: 'none' })
    }
  }
}

function refreshStatus() {
  loadStatus(true)
}

function goVerify() {
  uni.navigateTo({ url: '/pages/blogger/verify' })
}

function goProfile() {
  uni.navigateTo({ url: '/pages/blogger/profile' })
}

onShow(() => loadStatus(false))
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx; }
.status-card, .info-card { background: #fff; border-radius: 24rpx; padding: 32rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); margin-bottom: 24rpx; }
.status-card { text-align: center; }
.status-icon { font-size: 88rpx; margin-bottom: 16rpx; }
.status-title { font-size: 36rpx; font-weight: 700; color: #303133; margin-bottom: 12rpx; }
.status-desc { font-size: 26rpx; color: #606266; line-height: 1.6; }
.status-pending { background: #fff7e6; }
.status-approved { background: #f6ffed; }
.status-rejected { background: #fff2f0; }
.reason-box { margin-top: 24rpx; padding: 24rpx; border-radius: 18rpx; background: rgba(255,255,255,0.78); text-align: left; }
.reason-label { font-size: 24rpx; color: #cf1322; font-weight: 600; margin-bottom: 10rpx; }
.reason-text { font-size: 26rpx; color: #595959; line-height: 1.6; }
.section-title { font-size: 30rpx; font-weight: 700; color: #303133; margin-bottom: 20rpx; }
.info-row { display: flex; justify-content: space-between; gap: 20rpx; padding: 16rpx 0; border-bottom: 1rpx solid #f5f7fa; }
.info-row:last-child { border-bottom: none; }
.info-label { font-size: 26rpx; color: #909399; }
.info-value { font-size: 28rpx; color: #303133; text-align: right; flex: 1; }
.actions { padding: 8rpx; }
.primary-btn, .secondary-btn { width: 100%; height: 96rpx; border-radius: 48rpx; border: none; font-size: 32rpx; }
.primary-btn { background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; }
.secondary-btn { background: #fff; color: #764ba2; border: 2rpx solid #764ba2; }
.primary-btn::after, .secondary-btn::after { border: none; }
</style>
