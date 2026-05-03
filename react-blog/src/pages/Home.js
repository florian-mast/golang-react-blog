import { Link } from "react-router-dom";

import React, { useState, useEffect } from 'react';

// React backend API endpoint and API token
const API_ENDPOINT = 'http://localhost:8080/posts';

const Home = () => {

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

  return (
    <div>
      <h2>Latest Posts</h2>
      {
      posts.map((post) => (
        <div key={post.id} className="post-preview">
          <p>{post.publishedDate}</p>
          <h3><Link to={`/post/${post.id}`}>{post.title}</Link></h3>
          <p>{post.excerpt} ...</p>
          <hr />
        </div>
      ))}
    </div>
  );
};

export default Home;