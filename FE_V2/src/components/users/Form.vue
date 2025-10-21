<script setup>
import { ref, watch } from "vue";
import axios from "axios";
import BASE_HOST from "../../api/api_base";
// ✅ State data form
const name = ref("");
const email = ref("");
const id = ref("");
const message = ref("");
const emit = defineEmits(["submitForm"]);
const props = defineProps({
  userEdit: Object,
});
// ✅ Fungsi kirim data ke backend
const submitForm = async () => {
  try {
    if (id.value) {
      const res = await axios.put(`${BASE_HOST}/users/${id.value}`, {
        name: name.value,
        email: email.value,
      });
      message.value = `✅ User ${res.data.data.name} updated successfully`;
      name.value = "";
      email.value = "";
      id.value = null;
      emit("submitForm");
      return;
    }
    const res = await axios.post(`${BASE_HOST}/users/`, {
      name: name.value,
      email: email.value,
    });
    message.value = `✅ User ${res.data.data.name} created successfully`;
    name.value = "";
    email.value = "";
    emit("submitForm");
    return;
  } catch (err) {
    console.error(err);
    message.value = "❌ Failed to create user";
  }
};

watch(props, () => {
  console.log("test", props.userEdit);
  name.value = props.userEdit.Name;
  email.value = props.userEdit.Email;
  id.value = props.userEdit.ID;
});
</script>

<template>
  <div class="form-container">
    <h1>User Form</h1>

    <form @submit.prevent="submitForm" class="form">
      <div class="form-group">
        <label for="name">Name</label>
        <input
          v-model="name"
          id="name"
          type="text"
          placeholder="Enter name"
          required
        />
      </div>

      <div class="form-group">
        <label for="email">Email</label>
        <input
          v-model="email"
          id="email"
          type="email"
          placeholder="Enter email"
          required
        />
      </div>

      <button type="submit">Submit</button>
    </form>

    <p class="message">{{ message }}</p>
  </div>
</template>

<style scoped>
.form-container {
  max-width: 400px;
  margin: 40px auto;
  padding: 20px;
  background: #000000;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}
h1 {
  text-align: center;
  margin-bottom: 20px;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 15px;
}
.form-group {
  display: flex;
  flex-direction: column;
}
input {
  padding: 10px;
  border: 1px solid #ccc;
  border-radius: 8px;
  font-size: 14px;
}
button {
  background: #42b883;
  color: white;
  border: none;
  padding: 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.3s;
}
button:hover {
  background: #359a6a;
}
.message {
  margin-top: 10px;
  text-align: center;
  color: #333;
}
</style>
