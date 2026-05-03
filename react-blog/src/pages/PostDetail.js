import { useParams } from "react-router-dom";

import React, { useState, useEffect } from 'react';

// React backend API endpoint and API token
const API_ENDPOINT = 'http://localhost:8080/posts';


const PostDetail = () => {

    const [posts, setPosts] = useState([]);

  useEffect(()=>{
    // Call Codehooks backend API
    const fetchData = async () => {
      const response = await fetch(API_ENDPOINT, {
        method: "GET",
        //headers: { "x-apikey": API_KEY }
      });
      const data = await response.json();
      // Change application state and reload
      console.log(data);

      setPosts(data);
    }
    fetchData();
  },[])

  const { id } = useParams();

  const post = posts.find((p) => parseInt(p.id) === parseInt(id));

  if (!post) {
    return <h2>Post not found.</h2>;
  }

  return (
    <div>
      <h2>{post.title}</h2>
      <p>{post.content}</p>
      <p><i>{post.publishedDate}</i></p>
    </div>
  );
};

export default PostDetail;