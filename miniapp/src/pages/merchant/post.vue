<template>
  <view class="container">
    <view class="form-card">
      <view class="form-title">发布新商单</view>

      <view class="form-item">
        <view class="form-label required">标题</view>
        <input v-model="form.title" class="form-input" maxlength="50" placeholder="如：上海餐厅探店图文笔记" />
      </view>

      <view class="form-item">
        <view class="form-label required">类型</view>
        <picker mode="selector" :range="categoryOptions" range-key="label" :value="categoryIndex" @change="handleCategoryChange">
          <view class="picker-field">{{ selectedCategoryLabel || '请选择商单类型' }}</view>
        </picker>
      </view>

      <view class="form-item">
        <view class="form-label required">城市</view>
        <input v-model="form.city" class="form-input" placeholder="请输入城市" />
      </view>

      <view class="form-item">
        <view class="form-label">详细地址</view>
        <input v-model="form.location" class="form-input" placeholder="请输入详细地址" />
      </view>

      <view class="form-item">
        <view class="form-label required">预算</view>
        <view class="inline-field">
          <input v-model="form.budget" class="form-input" type="number" placeholder="请输入预算金额" />
          <text class="unit">元</text>
        </view>
      </view>

      <view class="form-item">
        <view class="form-label required">截止日期</view>
        <picker mode="date" :value="form.deadline" @change="handleDateChange">
          <view class="picker-field">{{ form.deadline || '请选择截止日期' }}</view>
        </picker>
      </view>

      <view class="form-item">
        <view class="form-label">笔记要求</view>
        <textarea v-model="form.requirements" class="form-textarea" maxlength="300" placeholder="如：需原创图文、带门店定位、发布时间要求等" />
      </view>

      <view class="form-item no-margin">
        <view class="form-label">详细描述</view>
        <textarea v-model="form.description" class="form-textarea description-textarea" maxlength="500" placeholder="补充活动亮点、合作流程、到店时间等信息" />
      </view>
    </view>

    <button class="submit-btn" :disabled="submitting" @tap="handleSubmit">{{ submitting ? '发布中...' : '立即发布' }}</button>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { api } from '../../utils/request'

const submitting = ref(false)
const form = reactive({
  title: '',
  category: '',
  city: '',
  location: '',
  budget: '',
  deadline: '',
  requirements: '',
  description: '',
})

const categoryOptions = [
  { label: '餐饮', value: 'restaurant' },
  { label: '住宿', value: 'hotel' },
  { label: '美妆', value: 'beauty' },
  { label: '娱乐', value: 'entertainment' },
  { label: '其他', value: 'other' },
]

const categoryIndex = computed(() => Math.max(categoryOptions.findIndex((item) => item.value === form.category), 0))
const selectedCategoryLabel = computed(() => categoryOptions.find((item) => item.value === form.category)?.label || '')

function handleCategoryChange(event: any) {
  const index = Number(event.detail.value || 0)
  form.category = categoryOptions[index]?.value || ''
}

function handleDateChange(event: any) {
  form.deadline = event.detail.value
}

async function handleSubmit() {
  if (!form.title.trim()) {
    uni.showToast({ title: '请填写标题', icon: 'none' })
    return
  }
  if (!form.category) {
    uni.showToast({ title: '请选择类型', icon: 'none' })
    return
  }
  if (!form.city.trim()) {
    uni.showToast({ title: '请填写城市', icon: 'none' })
    return
  }
  if (!form.budget || Number(form.budget) <= 0) {
    uni.showToast({ title: '请填写有效预算', icon: 'none' })
    return
  }
  if (!form.deadline) {
    uni.showToast({ title: '请选择截止日期', icon: 'none' })
    return
  }

  submitting.value = true
  try {
    await api.createOrder({
      title: form.title.trim(),
      category: form.category,
      city: form.city.trim(),
      location: form.location.trim() || undefined,
      budget: Number(form.budget),
      deadline: form.deadline,
      requirements: form.requirements.trim() || undefined,
      description: form.description.trim() || undefined,
    })
    uni.showToast({ title: '发布成功', icon: 'success' })
    setTimeout(() => {
      uni.redirectTo({ url: '/pages/merchant/orders' })
    }, 500)
  } catch {
    uni.showToast({ title: '发布失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx 24rpx 60rpx; }
.form-card { background: #fff; border-radius: 20rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); padding: 32rpx; margin-bottom: 24rpx; }
.form-title { font-size: 34rpx; font-weight: 700; color: #303133; margin-bottom: 28rpx; }
.form-item { margin-bottom: 28rpx; }
.form-item.no-margin { margin-bottom: 0; }
.form-label { font-size: 28rpx; color: #303133; font-weight: 600; margin-bottom: 12rpx; }
.form-label.required::before { content: '*'; color: #f56c6c; margin-right: 6rpx; }
.form-input, .picker-field, .form-textarea { width: 100%; background: #f5f7fa; border-radius: 16rpx; box-sizing: border-box; font-size: 28rpx; color: #303133; }
.form-input, .picker-field { height: 88rpx; padding: 0 24rpx; display: flex; align-items: center; }
.inline-field { position: relative; }
.inline-field .form-input { padding-right: 72rpx; }
.unit { position: absolute; right: 24rpx; top: 50%; transform: translateY(-50%); color: #909399; font-size: 26rpx; }
.form-textarea { min-height: 180rpx; padding: 20rpx 24rpx; }
.description-textarea { min-height: 240rpx; }
.submit-btn { width: 100%; height: 96rpx; line-height: 96rpx; border-radius: 48rpx; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; border: none; font-size: 32rpx; font-weight: 700; }
.submit-btn::after { border: none; }
</style>
